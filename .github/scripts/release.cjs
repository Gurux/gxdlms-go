// --------------------------------------------------------------------------
// Gurux Ltd
//
// Copyright (c) Gurux Ltd.
//
// This file is part of Gurux Device Framework.
//
// Commit: $Format:%H$
// Date:   $Format:%cI$
//
// This software is available under either of the following licenses:
//
// 1. GNU General Public License, version 2 only (GPL-2.0-only).
//    See the LICENSE file included with this distribution.
//
// 2. A commercial license granted by Gurux Ltd under a separate written
//    agreement. Use under this option requires a valid commercial license
//    and is governed by the terms of that agreement.
//
// If you have not obtained a commercial license from Gurux Ltd,
// use of this software is governed by GPL-2.0-only.
//
// Commercial licensing: https://www.gurux.fi/
//
// SPDX-License-Identifier: GPL-2.0-only OR LicenseRef-Gurux-Commercial
// --------------------------------------------------------------------------

'use strict';

const { execFileSync } = require('node:child_process');

// git returns trimmed output without passing repository data through a shell.
function git(...args) {
  return execFileSync('git', args, { encoding: 'utf8' }).trim();
}

// nextTag advances only the patch component of the highest stable v1 tag, starting at v1.0.1.
function nextTag(tags) {
  let minor = 0n;
  let patch = 0n;
  for (const tag of tags) {
    const match = /^v1\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/.exec(tag);
    if (!match) continue;
    const [, m, p] = match;
    if (BigInt(m) > minor || (BigInt(m) === minor && BigInt(p) > patch)) {
      minor = BigInt(m);
      patch = BigInt(p);
    }
  }
  return `v1.${minor}.${patch + 1n}`;
}

function recordedTag(sha) {
  const tags = git('tag', '--points-at', sha).split('\n')
    .filter(tag => /^v1\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/.test(tag));
  if (tags.length > 1) throw new Error('Ambiguous release for ' + sha);
  return tags[0];
}

// publish serially verifies and releases newly pushed first-parent commits.
// Existing tags make retries safe, including failures after pushing a tag.
async function publish({ github, context, core }) {
  const { owner, repo } = context.repo;
  const before = context.payload.before;
  const after = context.sha;
  git('fetch', '--tags', 'origin');
  // A repository's initial push releases its tip rather than its entire history.
  const commits = /^0+$/.test(before)
    ? [after]
    : git('rev-list', '--reverse', '--first-parent', `${before}..${after}`)
      .split('\n').filter(Boolean);

  git('config', 'user.name', 'github-actions[bot]');
  git('config', 'user.email', '41898282+github-actions[bot]@users.noreply.github.com');
  for (const sha of commits) {
    const tags = git('tag', '--list').split('\n').filter(Boolean);
    const existing = recordedTag(sha);
    const tag = existing || nextTag(tags);
    git('checkout', '--detach', sha);
    core.info(`Building ${sha} for ${tag}`);
    execFileSync('go', ['build', '-mod=readonly', './...'], { stdio: 'inherit' });
    const target = sha;
    if (!existing) {
      git('tag', '-a', tag, target, '-m', 'Release ' + tag + ' from ' + sha);
      git('push', 'origin', 'refs/tags/' + tag);
    }

    // Only a genuine 404 permits creation; authentication/API failures propagate.
    try {
      const { data } = await github.rest.repos.getReleaseByTag({ owner, repo, tag });
      if (data.draft) {
        await github.rest.repos.updateRelease({ owner, repo, release_id: data.id, draft: false });
      }
      core.info(`Release ${tag} already exists`);
    } catch (error) {
      if (error.status !== 404) {
        throw error;
      }
      await github.rest.repos.createRelease({
        owner, repo, tag_name: tag, name: tag, target_commitish: target,
        draft: false, prerelease: false, generate_release_notes: true,
      });
    }
    core.info(`Published ${tag} (${target})`);
  }
}

module.exports = publish;
module.exports.nextTag = nextTag;
