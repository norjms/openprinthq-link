# Contributing

Thank you for helping. A few things to know first:

- **License.** OpenPrintHQ Link is licensed under the GNU Affero General Public License v3.0 only.
  Contributions are accepted under the same license, and the project is not offered under any other
  license.
- **Sign-off.** Add a `Signed-off-by:` line to each commit (`git commit -s`), confirming you wrote the
  change or have the right to submit it under this license, as in the
  [Developer Certificate of Origin](https://developercertificate.org/).
- **Review.** Every change from outside the team is reviewed before it is merged. Releases are built
  from `main` by the release workflow and signed only after a maintainer approves them (see
  [CODE_SIGNING.md](CODE_SIGNING.md)).
- **Security.** Report security problems privately, as described in [SECURITY.md](SECURITY.md).
- **User guide.** Every change works out what the user guide needs, in the same work. Its chapters are
  `docs/guide*.md` in [openprinthq](https://github.com/norjms/openprinthq). When people can see a change (a window, a
  button, a word, a step in connecting), update the chapter there and link that pull request under "User guide"
  in this one. When the guide needs nothing, say why there.
- **Writing.** No em dashes in code, comments or documents; CI checks for them.
