/** A file that is copied into the build; the import is the path to it. */
declare module '*?asset' {
  const path: string
  export default path
}
