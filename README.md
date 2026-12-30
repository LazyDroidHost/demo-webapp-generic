# LazyDroidHost web app demo

One button for everybody, and a number that counts the presses. It is a small **Go program with a SQLite database** that runs
on an Android phone, and the demo for web apps in [LazyDroidHost](https://github.com/LazyDroidHost/lazy-droid-host).

You can use it as a starting point for your own web app. You have one already?
[Bring your own](https://github.com/LazyDroidHost/lazy-droid-host/blob/main/docs/BRING-YOUR-OWN.md) says if it fits and what to change.

## Try it

1. Install [LazyDroidHost](https://github.com/LazyDroidHost/lazy-droid-host/releases/latest) on a phone with Android 9 or newer.
2. Add a website with the repository `LazyDroidHost/demo-webapp-generic`.
3. Tap **Install Runner 1**, and open the address that the app shows.

Under **Settings** > **Settings of the web app**, you can change the headline and the color, and set a password. With it, you can
set the number back to zero on the page.

The number stays when the web app is updated, or when the phone restarts.

**What it stores:** the time of each press. Nothing about who pressed.

## Make your own

1. Copy this repository. In `ldh.json`, `scripts/build.sh` and `.gitignore`, change the names.
2. Get [`ldh`](https://github.com/LazyDroidHost/ldh-cli#install), and create a
   key with `ldh new-key`. Keep a copy in a safe place.
3. Put the text of the key file into the repository secret `LDH_SIGNING_KEY`:
   `gh secret set LDH_SIGNING_KEY < the-key-file`
4. Push a tag such as `v1.0.0`. The [release workflow](.github/workflows/release.yml) builds, packs, signs and publishes it.

With the key in a secret, whoever gets into your GitHub account can publish in your name. If your web app has data that
matters, sign on your computer instead. The [guide](https://github.com/LazyDroidHost/lazy-droid-host/blob/main/docs/WEB-APPS.md)
shows how, and what a program has to do to run on a phone.

## What is where

| File | What it does |
| --- | --- |
| `main.go` | The program: web server, database, live updates |
| `page/` | The page in the browser. It becomes a part of the program |
| `ldh.json` | Tells LazyDroidHost which file to start, what to ask the user, and where the web app says that all is well |
| `scripts/build.sh` | Builds it for new and old Android phones |
| `scripts/test.sh` | Starts it on your computer, and checks that it keeps its data |

## Development

Needs Go. For a phone, also the [Android NDK](https://developer.android.com/ndk/downloads).

```sh
go run .                   # http://127.0.0.1:8080
scripts/test.sh
ANDROID_NDK_HOME=/path/to/ndk scripts/build.sh
ldh pack build             # makes ldh-app.zip
```

## License

[0BSD](LICENSE): copy anything here, no credit needed.
