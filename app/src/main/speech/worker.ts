/**
 * Turns speech into text, in a process of its own: the model needs more than a gigabyte of memory,
 * and all of it is given back when this process ends.
 */
import { readFile } from 'node:fs/promises'
import { constants, availableParallelism, setPriority } from 'node:os'
import { join } from 'node:path'
import { pathToFileURL } from 'node:url'
import * as ort from 'onnxruntime-web'
import loader from '../../../node_modules/onnxruntime-web/dist/ort-wasm-simd-threaded.mjs?asset'
import wasm from '../../../node_modules/onnxruntime-web/dist/ort-wasm-simd-threaded.wasm?asset'
import { joinPieces, parseVocab, splitAtSilence, walk } from './decode'
import { MODEL_FILES, type SpeechReply, type SpeechRequest } from './model'

const LAYERS = 2
const WIDTH = 640

type Recognise = (samples: Float32Array) => Promise<string>

async function load(folder: string): Promise<Recognise> {
  ort.env.wasm.wasmPaths = { mjs: pathToFileURL(loader).href }
  ort.env.wasm.wasmBinary = await readFile(wasm)
  // Half of the computer stays free for the person who uses it.
  ort.env.wasm.numThreads = Math.min(4, Math.ceil(availableParallelism() / 2))
  const open = async (name: string): Promise<ort.InferenceSession> =>
    ort.InferenceSession.create(await readFile(join(folder, name)), {
      executionProviders: ['wasm'],
    })
  const sound = await open(MODEL_FILES.sound.name)
  const encoder = await open(MODEL_FILES.encoder.name)
  const decoder = await open(MODEL_FILES.decoder.name)
  const vocab = parseVocab(await readFile(join(folder, MODEL_FILES.vocab.name), 'utf8'))
  const blank = vocab.length - 1

  const part: Recognise = async (samples) => {
    const { features, features_lens } = await sound.run({
      waveforms: new ort.Tensor('float32', samples, [1, samples.length]),
      waveforms_lens: new ort.Tensor('int64', [BigInt(samples.length)], [1]),
    })
    const heard = await encoder.run({ audio_signal: features!, length: features_lens! })
    const [, depth = 0, stride = 0] = heard.outputs!.dims
    const data = heard.outputs!.data as Float32Array
    const frames = Number((heard.encoded_lengths!.data as BigInt64Array)[0])
    const empty = (): ort.Tensor =>
      new ort.Tensor('float32', new Float32Array(LAYERS * WIDTH), [LAYERS, 1, WIDTH])
    const found = await walk(frames, blank, [empty(), empty()], async (frame, last, state) => {
      const now = new Float32Array(depth)
      for (let i = 0; i < depth; i++) now[i] = data[i * stride + frame]!
      const out = await decoder.run({
        encoder_outputs: new ort.Tensor('float32', now, [1, depth, 1]),
        targets: new ort.Tensor('int32', [last], [1, 1]),
        target_length: new ort.Tensor('int32', [1], [1]),
        input_states_1: state[0]!,
        input_states_2: state[1]!,
      })
      return {
        scores: out.outputs!.data as Float32Array,
        state: [out.output_states_1!, out.output_states_2!],
      }
    })
    return joinPieces(found.map((i) => vocab[i] ?? ''))
  }

  return async (samples) => {
    const texts: string[] = []
    for (const piece of splitAtSilence(samples)) texts.push(await part(piece))
    return texts.filter(Boolean).join(' ')
  }
}

try {
  setPriority(constants.priority.PRIORITY_BELOW_NORMAL)
} catch {
  // It then works at the normal speed.
}

let model: Promise<Recognise> | null = null
process.parentPort.on('message', ({ data }: { data: SpeechRequest }) => {
  model ??= load(data.folder)
  const reply = (message: SpeechReply): void => process.parentPort.postMessage(message)
  model
    .then((recognise) => recognise(data.samples))
    .then(
      (text) => reply({ text }),
      (error: unknown) => reply({ error: error instanceof Error ? error.message : String(error) }),
    )
})
