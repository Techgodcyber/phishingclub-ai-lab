# Move the lab to another computer

Follow the steps in order. After each step, check the "Expected" line before you go on. Replace the placeholders: `<you>` is your Windows user name, and `<transfer-folder>` is the folder you copy to on the old PC.

The old PC's repo is `C:\Users\presh\Downloads\phishclub\phishingclub`. Its WSL path is `/mnt/c/Users/presh/Downloads/phishclub/phishingclub`.

## What you need

- The transfer folder from the old PC, on a USB drive or in encrypted storage. It holds the lab database, private certificates, and optionally the mitmproxy certificate authority.
- A GitHub login for Techgodcyber.
- Administrator rights on the new PC, to edit the hosts file.

## Part 1: On the old PC, before you leave

- [ ] **1. Push any work that is not on GitHub yet.**

  In Ubuntu on WSL:

  ```
  cd /mnt/c/Users/presh/Downloads/phishclub/phishingclub
  git status --short
  ```

  Expected: you see your own changes and many vendor or build-script files. Those vendor and build-script files only show line-ending changes, so do not commit them. To confirm, run `git diff --ignore-cr-at-eol --stat`. Only your files should be listed.

  If you changed files on purpose, add them by name, commit, and push:

  ```
  git add <file1> <file2>
  git commit -m "<what changed>" -m "Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>"
  git push backup ai-lab-backup:main
  ```

  Expected: the push ends with a line showing `ai-lab-backup -> main`.

- [ ] **2. Stop the stack so the database stops changing.**

  ```
  cd /mnt/c/Users/presh/Downloads/phishclub/phishingclub
  docker compose down
  ```

  Expected: the containers are removed. Your data stays in the files and Docker volumes.

- [ ] **3. Copy the files into a transfer folder.** Use today's date in the folder name. In PowerShell:

  ```
  $src = 'C:\Users\presh\Downloads\phishclub\phishingclub'
  $dest = 'C:\Users\presh\Documents\phishclub-lab-backup-YYYY-MM-DD'
  New-Item -ItemType Directory -Force -Path "$dest\dev" | Out-Null
  Copy-Item "$src\.env" "$dest\.env"
  Copy-Item "$src\backend\.dev\*" "$dest\dev" -Recurse -Force
  ```

  Expected: `$dest\dev` contains `db.sqlite3`, `db.sqlite3-wal`, `db.sqlite3-shm`, `certs` and `assets`. Keep the three `db.sqlite3*` files together. A database copied without its `-wal` file can miss recent changes.

- [ ] **4. Optional: copy the mitmproxy certificate authority.** Do this only if you use mitmproxy. In Ubuntu on WSL:

  ```
  mkdir -p /mnt/c/Users/presh/Documents/phishclub-lab-backup-YYYY-MM-DD/mitmproxy
  docker run --rm -v phishingclub_mitmproxy_data:/data -v /mnt/c/Users/presh/Documents/phishclub-lab-backup-YYYY-MM-DD/mitmproxy:/out alpine sh -c 'cp -r /data/. /out/'
  ```

  Expected: the `mitmproxy` folder contains `mitmproxy-ca.pem` and `mitmproxy-ca.p12`. These are private keys. Without this step, mitmproxy creates a new certificate authority on the new PC, and any trust you set up for the old one must be redone.

- [ ] **5. Note the lab domains.** Open `C:\Windows\System32\drivers\etc\hosts` and note every line that contains `lab`. This PC has:

  ```
  127.0.0.1 lab-gate.test
  127.0.0.1 lab-phishing.test
  127.0.0.1 lab-wizard-test.test
  ```

  Expected: `lab-gate.test` appears twice in the file. One line is enough.

- [ ] **6. Store the transfer folder safely.** Put it on a USB drive or in encrypted storage. It holds private keys, the database with captured lab credentials, and the AI keys. Do not upload it to GitHub, email it, or put it in a shared drive.

## Part 2: On the new PC

- [ ] **1. Install Docker in Ubuntu on WSL 2.** Use the same setup as the old PC, following Docker's install guide for Ubuntu. Then check, in an Ubuntu terminal:

  ```
  docker version
  docker compose version
  ```

  Expected: both commands print a version number.

- [ ] **2. Install Git for Windows and GitHub CLI** if they are missing. Check with `git --version` and `gh --version`.

- [ ] **3. Sign in to GitHub as Techgodcyber.**

  ```
  gh auth login
  ```

  Choose GitHub.com, HTTPS, and log in with a web browser. Then check:

  ```
  gh api user --jq .login
  ```

  Expected: `Techgodcyber`.

- [ ] **4. Clone the private repo into a folder named `phishingclub`.** The folder name matters. Docker builds volume and container names from the folder name, so `phishingclub` gives `phishingclub_mitmproxy_data`, matching the old PC. Any other name renames the volumes, and step 8 would copy into an empty volume.

  ```
  git clone https://github.com/Techgodcyber/phishingclub-ai-lab.git C:\Users\<you>\lab\phishingclub
  git -C C:\Users\<you>\lab\phishingclub log --oneline -1
  ```

  Expected: the clone finishes, and the log shows the latest commit from the old PC.

- [ ] **5. Copy the transfer folder into the clone.** In PowerShell:

  ```
  $dest = 'C:\Users\<you>\lab\phishingclub'
  Copy-Item "<transfer-folder>\.env" "$dest\.env"
  New-Item -ItemType Directory -Force -Path "$dest\backend\.dev" | Out-Null
  Copy-Item "<transfer-folder>\dev\*" "$dest\backend\.dev" -Recurse -Force
  ```

  Expected: `backend\.dev\db.sqlite3` exists. To start with an empty lab instead, delete `db.sqlite3`, `db.sqlite3-wal` and `db.sqlite3-shm` from `backend\.dev` after copying. Keep `certs` and `assets`.

- [ ] **6. Add the lab domains to the hosts file.** Open Notepad as administrator, open `C:\Windows\System32\drivers\etc\hosts`, add these lines at the end, and save:

  ```
  127.0.0.1 lab-phishing.test
  127.0.0.1 lab-wizard-test.test
  127.0.0.1 lab-gate.test
  ```

  Add any other lab domains you used. Then check in PowerShell:

  ```
  Select-String -Path C:\Windows\System32\drivers\etc\hosts -Pattern lab
  ```

  Expected: the lines you added are listed.

- [ ] **7. Start the stack.** In Ubuntu on WSL:

  ```
  cd /mnt/c/Users/<you>/lab/phishingclub
  docker compose up -d --build
  docker compose ps
  ```

  Expected: every service shows as running. The first build can take a long time. If a service stops, run `docker compose logs --tail 100 backend` and read the last lines.

  If Docker reports that port 80, 443, 8002 or 8003 is in use, another program has that port. Stop that program and run the command again.

- [ ] **8. Optional: restore the mitmproxy certificate authority.** Do this only if you exported it in Part 1, step 4. The volume must exist first, so run this after step 7:

  ```
  docker compose stop mitmproxy
  docker run --rm -v phishingclub_mitmproxy_data:/data -v /mnt/c/Users/<you>/Documents/<transfer-folder>/mitmproxy:/in alpine sh -c 'cp -r /in/. /data/'
  docker compose start mitmproxy
  ```

  Expected: `docker volume ls` lists `phishingclub_mitmproxy_data`.

- [ ] **9. Open the admin UI.** Go to `https://127.0.0.1:8003`. The browser warns about the certificate, because the lab uses local certificates. Accept it for this local address only.

  If you copied the database, log in with your existing admin account. If you did not, the lab starts empty and you set it up as on a fresh install.

- [ ] **10. Check the AI keys.** Open Settings > AI Assistant. A key you saved in the dashboard shows as saved. If it shows as not set, paste the key again there. Do not rely on `.env`.

- [ ] **11. Check Results.** Open the Results page from the sidebar. If you copied the database, your campaigns are listed.

- [ ] **12. Optional: test a lure.** On Results, open a campaign, go to Recipient links and click Copy. Add `&email=test@lab-wizard-test.test` to the end of the link and open it. Expected: the username field shows that email. This needs the lab domain in the hosts file and the proxy ports free.

## Part 3: After the move

- [ ] Do not run the old PC and the new PC at the same time with the same lab domains. They would conflict, and their databases would drift apart.
- [ ] Keep one copy of the transfer folder, stored privately. Delete any other copies.
- [ ] On the new PC, `origin` is the private repo. Commit your changes there and push with `git push origin main`.

## Common mistakes

- Copying the database while the stack runs. Run `docker compose down` first.
- Copying `db.sqlite3` without `db.sqlite3-wal` and `db.sqlite3-shm`.
- Cloning into a folder with another name, which renames the Docker volumes.
- Setting API keys only in `.env`. The containers do not receive them. Use Settings > AI Assistant.
- Sending the transfer folder through GitHub, email or a shared drive.
- Running `git add -A` or `git add .` on the Windows PC. This picks up line-ending changes in vendor files.
- Using `IMPLEMENTATION_STEPS.md` for setup. It has an old path and outdated status lines.
