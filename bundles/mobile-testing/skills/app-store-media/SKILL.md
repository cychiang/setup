---
name: app-store-media
description: "Captures App Store screenshots and app preview videos from the real iOS app, the same every run, and checks them against Apple's specifications before upload. Covers a separate capture entry point with fixed data, throwaway simulators, a pinned status bar, native sizes, and a checker for sizes, alpha, missing or extra files and preview format. Use when making, updating or checking App Store screenshots or preview videos."
---

# App Store screenshots and previews

The goal is store images that show the real app, come out identical on every run, and pass Apple's checks before anyone uploads them.

## Apple's limits

Read the limits from Apple's pages each time, because they change. Do not copy numbers from memory or from this skill.

- Screenshot sizes, formats and counts: https://developer.apple.com/help/app-store-connect/reference/app-information/screenshot-specifications
- App preview length, codecs, frame rate and accepted resolutions: https://developer.apple.com/help/app-store-connect/reference/app-information/app-preview-specifications
- What screenshots may show (App Review Guidelines 2.3, accurate metadata): https://developer.apple.com/app-store/review/guidelines/#accurate-metadata

Two rules from those pages decide how capture works:

- Images can't include alpha channels or transparencies.
- App previews use Apple's accepted resolution, not the device resolution. Screenshots use the device's own pixel size.

## Capture the real app from its own entry point

- Add a separate entry point for capture, such as a second app target or scheme. It builds the app's real screens and gives them fixed data: fixed accounts, content and dates.
- That entry point never starts ads, consent prompts, analytics, crash reporting or remote config. It doesn't call them, so nothing has to switch them off.
- Leave the app's own code alone. Do not add screenshot flags or branches to it. When a screen can't take fixed data from outside, ask the user before you change it.
- Turn animations off in the entry point, so every capture finds the screen at rest.
- Drive the screens with Maestro flows, following the `maestro` skill, and take each image with `takeScreenshot` or `xcrun simctl io <udid> screenshot`.

## Throwaway simulators and a pinned status bar

Create the simulators for the run and delete them afterwards, so no personal accounts, photos or notifications show up. Pick each device type from `xcrun simctl list devicetypes` by the screen size Apple asks for.

```sh
udid=$(xcrun simctl create store-capture "<device type>" "<runtime>")
trap 'xcrun simctl shutdown "$udid" 2>/dev/null; xcrun simctl delete "$udid"' EXIT
xcrun simctl boot "$udid"
xcrun simctl bootstatus "$udid" -b
xcrun simctl ui "$udid" appearance light
xcrun simctl status_bar "$udid" override --time 9:41
xcrun simctl status_bar "$udid" override --dataNetwork wifi --wifiMode active --wifiBars 3 \
  --cellularMode active --cellularBars 4 --batteryState charged --batteryLevel 100
```

- Set `--time` in its own call, as above. Some Xcode versions take an ISO date in `--time`. Combined with other options there, the status bar drops the year and shows the wrong weekday. Xcode 27.3 takes only a time such as `9:41` and rejects ISO dates. There, any date on screen comes from the entry point's fixed data.
- Set the language per run with the launch arguments `-AppleLanguages "(de)" -AppleLocale de_DE`, or with Maestro's `launchApp` `arguments`.
- Capture each image twice and compare checksums. Different bytes mean something on screen is not fixed yet, such as a clock, a random value or an animation.

## Sizes and alpha

- Capture at the device's native pixel size. Never resize a screenshot. A resized image is blurry or has the wrong aspect ratio.
- `xcrun simctl io <udid> screenshot --type=png` writes a PNG with an alpha channel, which Apple rejects. Capture with `--type=jpeg`, which keeps the size and has no alpha, or convert without resizing: `sips -s format jpeg -s formatOptions best in.png --out out.jpg`.
- Record previews with `xcrun simctl io <udid> recordVideo --codec=h264 <file>.mov`. Then convert the file to the accepted resolution, frame rate and length on Apple's preview page. A preview is the one file that gets resized.

## Check before anyone uploads

Copy [scripts/check-media.sh](scripts/check-media.sh) into the project. Keep a list of every file the upload should contain, one per line, with the numbers taken from Apple's pages:

```
# path                              kind   size       length  fps  codec
en-US/iphone/01-home.jpg            image  <W>x<H>
en-US/iphone/preview.mp4            video  <W>x<H>    15-30   30   h264
```

`scripts/check-media.sh <media folder> <list file>` fails on any of these:

- a listed file that is missing;
- a file in the folder that is not listed;
- an image of the wrong pixel size, with an alpha channel, or not PNG or JPEG;
- a video with the wrong size, length, frame rate or codec.

It reads image sizes with `sips` on macOS and video details with `ffprobe`. When a tool is missing, it fails and says so. It never passes a file it could not check. It ends with one `PASS:` or `FAIL:` line.

A passing check is not the last step. Look at one image per device size and language, as a person would, before upload. The checker can't tell a blank screen, a debug banner or a cut-off translation from a good image.

## Upload

Upload screenshots and previews, and change the store listing, only when the user confirms. Show them the checker's result and the images you looked at first.
