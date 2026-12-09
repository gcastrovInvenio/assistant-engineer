# ADR 0007: Draw diagrams and write documents in our own code

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-21

## Context

Diagrams explain better than paragraphs (StR-09) and users need Word-compatible files (StR-14). Rendering tools and document libraries would add downloads and trust.

## Decision

Implement a small text format for diagrams that is laid out and drawn as SVG and PNG, including a 5x7 bitmap font with composed accents; and write DOCX and ODT files directly as zip archives of XML. A fenced `diagram` block in a document is rendered at export. If DOCX or ODT cannot be written, Markdown is written with a warning and no content is lost. Web images are never downloaded.

## Consequences

No third-party code and no network. The drawing is plain and limited to Latin letters; characters it cannot draw are reported. Files were checked for well-formed structure but not opened in Word or LibreOffice (see [testing](../testing.md)).
