# nina-visitor-plugin

The office's visitor form (GDPR) for Nina, as a plugin of its own.

1. **Greeting.** When Nina greets a visitor at reception, she asks them to sign the visitor form and brings it up on
   her screen (her tool `visitor_form`).
2. **Signing.** The visitor reads the office's notice, types their name and signs with a pen on the screen. Nina fills
   in the date.
3. **Kept.** The signed form goes to her Google Drive as a PDF, in the folder **Visitors** (made at the first signing).
   Nothing of the visitor is kept on the device or in her logs: the card's answers reach it through her event log
   (her panel streams a plugin's events), so they carry the form's field names and its text, never a value.
4. **Told.** Each WhatsApp group the person chose on her WhatsApp card hears one line:
   *"Visitor arrived at HH:MM. Please be polite."*: never who.

## The template

One Google Doc, **Visitor form**, in her Drive's folder **Nina**: the office's own text, which the office manager
writes and replaces. Its placeholders:

| placeholder | filled by |
|---|---|
| `{{visitor_name}}` (or any other `{{word}}`) | the visitor, on the screen |
| `{{visit_date}}`, `{{date}}`, `{{time}}` | Nina |
| `{{visitor_signature}}`, `{{signature}}` | the pen (else at the end) |

Settings, each with a default: `visitor_template` (`Visitor form`: a Doc's name, in her folder "Nina" first, then
anywhere in her Drive; or a Doc's link) and `visitor_folder` (`Visitors`: her folder of that name, made at the first
signing, since she writes only into folders she made; or the link of one she made).

## Needs

- Nina with the token facility and her Google sign-in (Drive's `drive.file` and `drive.readonly`): the plugin uses
  her sign-in, not another plugin's.
- Her WhatsApp channel (the communication plugin) for the groups' message; without it the form is still kept.
- The camera plugin for a visitor's photo: once a form is signed, her world is told the album a photo goes to (its
  setting `photos_album`, default `Visitors`, the same name as the signed forms' folder) and how it is named (`visitor_form_<their name>_<date>`); she takes it
  with the camera's `camera_photo` only with the visitor's yes. This plugin calls no other; without the camera the
  line is only words.

## Build and test

    CGO_ENABLED=0 go test ./...                       # the form, and the module in Nina's own module host
    tinygo build -target=wasip1 -buildmode=c-shared -no-debug -opt=z -o nina-visitor.wasm ./cmd/nina-visitor

A tag `vX.Y.Z` (equal to `version:` in plugin.yaml) releases `nina-visitor.wasm`.

Apache License 2.0.
