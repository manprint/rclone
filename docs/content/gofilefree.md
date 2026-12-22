---
title: "Gofile (free accounts)"
description: "Rclone docs for Gofile with accounts without Premium"
versionIntroduced: "v1.77"
---

# Gofile (free accounts)

[Gofile](https://gofile.io) is a content storage and distribution
platform.

The [gofile](/gofile/) backend needs a Premium account as Gofile only
allows Premium accounts to list folders through its API. The
`gofilefree` backend works with accounts without Premium by listing
folders the way the Gofile web site does.

**Please read [How it works](#how-it-works) and
[Limitations](#limitations) before using this backend.** It relies on
undocumented behaviour of the Gofile web site which may change at any
time, and using it may be against the Gofile terms of service.

The initial setup involves logging in to the web interface and going
to the "My Profile" section. Copy the "Account API token" for use in
the config file.

## Configuration

Here is an example of how to make a remote called `remote`.  First run:

```console
rclone config
```

This will guide you through an interactive setup process:

```text
No remotes found, make a new one?
n) New remote
s) Set configuration password
q) Quit config
n/s/q> n

Enter name for new remote.
name> remote

Option Storage.
Type of storage to configure.
Choose a number from below, or type in your own value.
XX / Gofile (accounts without Premium)
   \ (gofilefree)
Storage> gofilefree

Option access_token.
API Access token
You can get this from the web control panel.
Enter a value.
access_token> YOURACCESSTOKEN

Edit advanced config?
y) Yes
n) No (default)
y/n> n

Configuration complete.
Options:
- type: gofilefree
- access_token: YOURACCESSTOKEN
Keep this "remote" remote?
y) Yes this is OK (default)
e) Edit this remote
d) Delete this remote
y/e/d> y
```

Once configured you can then use `rclone` like this (replace `remote` with the
name you gave your remote):

List directories and files in the top level of your Gofile

```console
rclone lsf remote:
```

To copy a local directory to a Gofile directory called backup

```console
rclone copy /home/source remote:backup
```

### How it works

Uploading, creating folders, renaming, setting modification times and
deleting work with any account using the documented Gofile API.

Listing folders through the API needs Premium, but the Gofile web site
lists folders for free accounts by signing each request with a website
token. The token is computed by a script served by Gofile
(`https://gofile.io/js/wt.obf.js`) which contains a secret Gofile
rotates regularly.

This backend downloads that script and runs it in a JavaScript
sandbox to compute the token. The sandbox has no access to the network
or the file system. The script is downloaded again every hour, and is
never used once it is older than 6 hours (counting the time the
computer was asleep), as Gofile may ban the IP address of clients using
retired secrets.

The token is computed from the user agent, so this backend always uses
the one set with `--gofilefree-user-agent`, which defaults to that of a
common web browser, instead of the one set with `--user-agent`.

If Gofile refuses a website token (`error-notPremium` or
`error-wrongToken`) rclone stops listing for 10 minutes rather than
risk getting the IP address banned, and so do the other rclone
processes using the same [cache directory](#shared-state). This
happens if Gofile changes how the token is computed, and also,
apparently, when using an IP address belonging to a data centre.

Gofile answers `error-wrongToken` when the `access_token` isn't valid
too, for example because it was reset. Rclone checks which of the two
was refused, and a wrong `access_token` only stops the remote using it.

### Rate limits

Gofile limits the rate of API calls by IP address and by account. The
limits are not documented and seem to depend on more than the number
of calls - listing folders which have just changed appears to count
more. When they are exceeded Gofile refuses all calls for about a
minute, and repeatedly exceeding them may get the IP address banned.

To stay clear of them:

- rclone makes at most one API call every 2 seconds by default, shared
  by all the `gofilefree` remotes in use, including those of other
  rclone processes using the same [cache directory](#shared-state).
  This can be changed with `--gofilefree-pacer-min-sleep`.
- Folder listings are cached for a minute by default and kept up to
  date with the changes rclone makes, so for example uploading files
  into a folder doesn't list it again for each file. Changes made
  outside rclone (for example on the web site) show up in listings once
  the cached listing expires. Looking up a single file or directory
  which isn't in a listing fetched more than 30 seconds ago (for each
  call the listing took) reads the listing again, so a file added
  outside rclone isn't duplicated by an upload with the same name.
  Removing a directory always asks Gofile whether it is empty, which
  takes one call. The cache time can be changed with
  `--gofilefree-listing-cache-time`.
- Listings are made with the same request parameters as the web site,
  which lists 100 items in each call without Premium.
- Files and directories removed at the same time are removed with one
  API call for up to 100 of them, as the web site does.
- The usage `rclone about` shows is cached for as long as the listings,
  or until rclone changes it.

If the limit is exceeded anyway, rclone pauses API calls for a minute,
or for as long as Gofile asks, and then makes them less often for a
while. The pause doubles each time the limit is exceeded again straight
after it. After 4 times in a row, or if the pause would be longer than
10 minutes, rclone stops with a fatal error instead of waiting, as
carrying on may get the IP address banned: wait at least 10 minutes
before trying again. If Gofile stops answering, which is what a banned
IP address sees, rclone waits 30 seconds between API calls.

Uploads and downloads aren't affected by these limits, but operations
on many directories need many API calls so will be slow. If Gofile rate
limits uploads or downloads they pause in the same way, separately
from the API calls.

To make fewer calls:

- Use `--transfers 3` or less, as the web site uploads at most 3 files
  at a time.
- Use `--no-update-dir-modtime` if the modification times of
  directories don't matter, as setting them takes an API call for each
  directory something was copied to.
- Don't use the web site, or other programs using the same account or
  IP address, while rclone is running, as their calls count towards the
  same limits.

### Shared state

Gofile counts the calls of all the programs using an IP address
together, so rclone processes share what they know about the limits in
the `gofilefree` directory of the rclone cache directory (see
`--cache-dir`): when the next call can be made, the pauses after the
limit was exceeded, a token having been refused and the script
computing the token, which is then downloaded once for all of them.
This matters with programs which run rclone many times, for example a
graphical interface running it for each folder opened.

The account ID and root folder ID of each access token are stored
there too, so they aren't read from Gofile again when rclone can't
save them in the config file. The access token itself isn't stored.

If the directory can't be written to, each rclone process keeps to the
limits on its own, and tries the directory again after 5 minutes.

### Modification times and hashes

Gofile supports modification times with a resolution of 1 second.

Gofile supports MD5 hashes, so you can use the `--checksum` flag.

### Restricted filename characters

In addition to the [default restricted characters set](/overview/#restricted-characters)
the following characters are also replaced:

| Character | Value | Replacement |
| --------- |:-----:|:-----------:|
| !         | 0x21  | ！           |
| "         | 0x22  | ＂           |
| *         | 0x2A  | ＊           |
| :         | 0x3A  | ：           |
| <         | 0x3C  | ＜           |
| >         | 0x3E  | ＞           |
| ?         | 0x3F  | ？           |
| \         | 0x5C  | ＼           |
| \|        | 0x7C  | ｜           |

File names can also not start or end with the following characters.
These only get replaced if they are the first or last character in the
name:

| Character | Value | Replacement |
| --------- |:-----:|:-----------:|
| .         | 0x2E  | ．           |

Invalid UTF-8 bytes will also be [replaced](/overview/#invalid-utf8),
as they can't be used in JSON strings.

### Root folder ID

You can set the `root_folder_id` for rclone.  This is the directory
(identified by its `Folder ID`) that rclone considers to be the root
of your Gofile drive.

Normally you will leave this blank and rclone will determine the
correct root to use itself and fill in the value in the config file.

However you can set this to restrict rclone to a specific folder
hierarchy.

In order to do this you will have to find the `Folder ID` of the
directory you wish rclone to display.

You can do this with rclone

```console
$ rclone lsf -Fip --dirs-only remote:
d6341f53-ee65-4f29-9f59-d11e8070b2a0;Files/
f4f5c9b8-6ece-478b-b03e-4538edfe5a1c;Photos/
d50e356c-29ca-4b27-a3a7-494d91026e04;Videos/
```

The ID to use is the part before the `;` so you could set

```text
root_folder_id = d6341f53-ee65-4f29-9f59-d11e8070b2a0
```

To restrict rclone to the `Files` directory.

<!-- autogenerated options start - DO NOT EDIT - instead edit fs.RegInfo in backend/gofilefree/gofilefree.go and run make backenddocs to verify --> <!-- markdownlint-disable-line line-length -->
<!-- autogenerated options stop -->

## Limitations

This backend depends on how the Gofile web site works rather than on
its documented API, so it may stop working at any time. Using it may
also be against the Gofile terms of service and could get your account
or IP address blocked. If you rely on Gofile, consider Premium and the
[gofile](/gofile/) backend instead.

Free accounts use temporary storage: according to the Gofile FAQ
content is kept for 10 days of inactivity, and longer as long as it
keeps being downloaded. Don't use free accounts for backups.

Free accounts are limited to 10,000 stored items. Uploads past that
fail with `error-limits`, which stops rclone with a fatal error as
nothing else can be stored.

Gofile moves files which weren't downloaded for too long to cold
storage and only gives them back to Premium accounts. It also pauses
the downloads without Premium from a server which is overloaded.
Rclone reports an error when downloading such files, and when Gofile
sends a page of its web site instead of the file.

Listing a folder which is private, protected by a password or expired
is an error, as Gofile doesn't say what is in it. So is listing a
folder of more than one page which keeps changing while it is read.

The Premium API features aren't available, so:

- Server-side copy isn't supported.
- Server-side move of files and directories only works for renames
  within the same directory. Other moves are done by downloading and
  uploading again.
- `rclone link` isn't supported.
- Recursive listing (`--fast-list`) isn't supported.

Gofile only supports filenames up to 255 characters in length, where a
character is a unicode character.

Directories should not be cached for more than 24h otherwise files in
the directory may not be downloadable. In practice this means when
using a VFS based rclone command such as `rclone mount` you should
make sure `--dir-cache-time` is less than `24h`.

### Duplicated files

Gofile is capable of having files with duplicated file names. For
instance two files called `hello.txt` in the same directory.

Rclone cannot sync that to a normal file system but it can be fixed
with the `rclone dedupe` command.

Duplicated files cause problems with the syncing and you will see
messages in the log about duplicates.

Use `rclone dedupe` to fix duplicated files.

Rclone tries not to make them: if Gofile doesn't answer when asked to
make a directory, rclone checks whether it was made before asking
again, and when it can't remove the file an upload replaces it removes
the upload instead.
