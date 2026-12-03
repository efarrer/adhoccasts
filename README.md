Ad-hoc Casts
============

A simple application for creating ad-hoc podcasts from directories of media.

------------------
About Ad-hoc Casts

Ad-hoc Casts is an easy way to generate ad-hoc podcasts from directories of media.
I often find talks on the internet that provide media. I want to listen to them
on my phone but listening to individual media files from the internet is much more
cumbersome than listening to a podcast. For example my podcast app can play the
audio at a higher speed, automatically delete audio when it's been played,
download the file when I'm not on a cellular connection, queue up multiple files
to play etc. With Ad-hoc Casts. I can quickly download one or more media files to my
raspberry pi and turn them into a podcast that can be subscribed to on my phone.

-----
Usage

Ad-hoc Casts embeds a Tailscale node (tsnet) and publishes the podcasts to the
internet with Tailscale Funnel at https://<hostname>.<tailnet>.ts.net/. No
Docker, tailscaled, or reverse proxy is needed.

./adhoccasts -dir /media/thumbdrive/adhoccasts/

Flags:
  -dir         Root directory where the application looks for podcast directories.
  -hostname    Tailscale hostname (default "adhoccasts").
  -state       Where the Tailscale node state is stored (default ~/.config/adhoccasts).
  -login-addr  Local address of the setup page served until the node is authorized
               (default ":8099", empty disables it).
  -local       Serve plain HTTP on this address without Tailscale, for development.
  -url         Public base url in -local mode.

First start: the node has to be added to your tailnet. Either set the
TS_AUTHKEY environment variable, or open http://<this machine>:8099/ (or the
login URL printed in the log) and click "Authorize this device". After that the
node identity is kept in the -state directory and no key is needed.

Tailnet requirements:
  * HTTPS certificates enabled (admin console, DNS page).
  * Funnel allowed for the node in the tailnet policy, e.g.
      "nodeAttrs": [{"target": ["autogroup:member"], "attr": ["funnel"]}]
  * Recommended: disable key expiry for the node so it doesn't drop off.

To run it as a systemd user service, see deploy/adhoccasts.service:

cp deploy/adhoccasts.service ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now adhoccasts
journalctl --user -u adhoccasts -f

For local development without Tailscale:

./adhoccasts -local :8080 -dir ~/Podcasts/

------------------------------------
Directory layout for ad-hoc podcasts
Each directory is it's own podcast and any media under that directory will be
treated as episodes. The title of the podcast is the portion of the directory
name before a double underscore. . The description is the portion after the
double underscore. Any single underscores will be converted to spaces. So a
podcast titled "Old Yeller" with the description of "A sad podcast about a dog"
Could be created by the following directory name:
"Old_Yeller__A_sad_podcast_about_a_dog"

------------
RSS feeds
It can also be used to create a simple RSS feed. This can be useful for sending notifications to your phone. Instead of
adding media files just create a file with the .feed extension. The name is used for the title (as with a podcast) and
the file contexts will be used for the description.

------------
Code Quality

This is a quick and dirty program that's currently at the "runs on my machine"
state. It could probably use a refactor and improved unit tests. Feel free to
use it, modify it and send patches. Don't use it as a good example of Go code
(it's not).
