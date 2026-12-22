# Governance

Atrium starts with a simple model: a benevolent dictator for life (BDFL) who gradually hands over to a group of maintainers.

## Roles

- **Project lead (BDFL).** Sets direction, makes the final call when there is no consensus, and appoints maintainers.
- **Maintainers.** Review and merge pull requests, triage issues, cut releases and enforce the [Code of Conduct](CODE_OF_CONDUCT.md). They are listed in [CODEOWNERS](.github/CODEOWNERS).
- **Contributors.** Anyone who sends an issue, a pull request, documentation or a review.

## Decisions

- Most decisions happen in issues and pull requests through lazy consensus: if nobody objects within a reasonable time, the change goes ahead.
- Larger changes (architecture, licensing, new network families, anything that adds outgoing traffic) need a written proposal in an issue or discussion and approval from the project lead and at least one other maintainer.
- Atrium will not add telemetry or required servers. Changing this principle needs a unanimous maintainer vote.

## Becoming a maintainer

Contributors with a sustained record of good changes and reviews can be invited by the project lead. Maintainers who are inactive for 12 months move to emeritus status.

## Moving beyond the BDFL

When there are at least three active maintainers, the project lead role becomes a maintainer vote (simple majority) and this document will be updated.

## License and copyright

All contributions are licensed under AGPL-3.0-only. Contributors keep their copyright and certify their work with a DCO sign-off (`git commit -s`). The license will not change without the agreement of all copyright holders, which in practice means it will not change.
