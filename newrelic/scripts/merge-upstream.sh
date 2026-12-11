#!/usr/bin/env bash
# -----------------------------------------------------------------------------
# merge-upstream.sh
#
# Purpose:
#   Merges changes from the upstream repository into the origin repository and
#   creates a pull request if there are changes to merge.
#
# How to run:
#   ./merge-upstream.sh
#   (Run from the newrelic/scripts directory)
#
# Environment variables:
#   UPSTREAM_REMOTE   - Optional. Name of the git remote for the upstream
#                       repository. Defaults to 'official'.
#   TARGET_REPO       - Optional. GitHub repository to create the pull request
#                       against in the format 'owner/repo'. Defaults to
#                       'newrelic/opentelemetry-demo'.
#   GH_TOKEN or GITHUB_TOKEN - Required. GitHub token with permissions to create
#                              issues and pull requests. gh auth login can also
#                              be used to authenticate the GitHub CLI prior to
#                              running this script. When used in GitHub Actions,
#                              the token should also have permissions to modify
#                              repository contents.
#
# Dependencies:
#   - git
#   - gh (GitHub CLI)
#   - Upstream remote must be configured in the local git repository
# -----------------------------------------------------------------------------
set -euo pipefail

source "$(dirname "$0")/common.sh"

check_tool_installed git
check_tool_installed gh

UPSTREAM_REMOTE="${UPSTREAM_REMOTE:-official}"
TARGET_REPO="${TARGET_REPO:-newrelic/opentelemetry-demo}"
MERGE_BASE="${MERGE_BASE:-}"
DISPLAY_MERGE_BASE=""
REPO_OWNER=$(parse_repo_owner)
TAG_REGEX='^([0-9a-fA-F]+),refs/tags/([0-9]+\.[0-9]+\.[0-9]+)$'
# Upstream files the fork deletes after every sync. A conflict on one of these
# (upstream edited it, the fork deleted it) does not stop the merge.
UPSTREAM_REMOVED_FILES=(.github/workflows/changelog.yml)

# Succeeds only when every conflicted path read from stdin is in
# UPSTREAM_REMOVED_FILES.
only_removed_files_conflict() {
  local conflicts
  conflicts=$(sed '/^$/d')
  [ -n "$conflicts" ] && ! grep -qvxF -f <(printf '%s\n' "${UPSTREAM_REMOVED_FILES[@]}") <<< "$conflicts"
}

git fetch $UPSTREAM_REMOTE

SYNC_TAG=""
if [ "$MERGE_BASE" == "" ]; then
  echo "MERGE_BASE is not set, using latest tag"
  TAGS=$(git ls-remote --tags --sort='-creatordate' $UPSTREAM_REMOTE | awk '{ print $1 "," $2 }')
  read -ra ATAGS <<< $TAGS
  for TAG in "${ATAGS[@]}"; do
    if [[ $TAG =~ $TAG_REGEX ]]; then
      MERGE_BASE=${BASH_REMATCH[1]}
      SYNC_TAG="${BASH_REMATCH[2]}"
      DISPLAY_MERGE_BASE="$UPSTREAM_REMOTE/$SYNC_TAG"
      echo "using latest tag $DISPLAY_MERGE_BASE as MERGE_BASE"
      break
    fi
  done
else
  SYNC_TAG="$MERGE_BASE"
  MERGE_BASE="$UPSTREAM_REMOTE/$MERGE_BASE"
  DISPLAY_MERGE_BASE="$MERGE_BASE"
  echo "using provided MERGE_BASE on $UPSTREAM_REMOTE: $DISPLAY_MERGE_BASE"
fi

echo "starting merge from $DISPLAY_MERGE_BASE"
git checkout main

# This repo only allows squash merges, so git ancestry can't tell us whether
# $SYNC_TAG was already synced (squash drops the merge commit's second
# parent). Compare against the tracked marker file instead - its content
# survives squashing even though the commit graph doesn't.
LAST_SYNCED_TAG=""
if [ -f "$UPSTREAM_SYNC_TAG_PATH" ]; then
  LAST_SYNCED_TAG=$(cat "$UPSTREAM_SYNC_TAG_PATH")
fi

if [ "$SYNC_TAG" == "$LAST_SYNCED_TAG" ]; then
  echo "main already synced with $DISPLAY_MERGE_BASE, no merge needed"
  exit 0
fi

echo "main last synced with upstream tag '$LAST_SYNCED_TAG', merging up to $DISPLAY_MERGE_BASE"
git checkout -b chore/sync-upstream_$TS

echo "merging changes from $DISPLAY_MERGE_BASE into local main branch"
MERGE_MSG="chore: sync with $DISPLAY_MERGE_BASE on $TS_FULL"
# Squash merges also hide the last synced tag from the merge base search, so
# git picks an older common commit and reports false conflicts. Use the
# marker tag as the merge base when it exists locally.
if [ -n "$LAST_SYNCED_TAG" ] && git rev-parse -q --verify "refs/tags/$LAST_SYNCED_TAG^{commit}" > /dev/null; then
  echo "using last synced tag $LAST_SYNCED_TAG as the merge base"
  if ! MERGE_TREE=$(git -C "$(git rev-parse --show-toplevel)" merge-tree --write-tree --name-only --merge-base "refs/tags/$LAST_SYNCED_TAG" HEAD "$MERGE_BASE"); then
    # Prints the conflicted paths: line 2 up to the first blank line.
    if ! sed -n '2,/^$/p' <<< "$MERGE_TREE" | only_removed_files_conflict; then
      echo "$MERGE_TREE"
      echo "merge failed, possibly due to conflicts"
      exit 1
    fi
  fi
  MERGE_COMMIT=$(git commit-tree "$(head -n 1 <<< "$MERGE_TREE")" -p HEAD -p "$MERGE_BASE" -m "$MERGE_MSG")
  git merge --ff-only "$MERGE_COMMIT"
elif ! git merge "$MERGE_BASE" -m "$MERGE_MSG"; then
  if ! git diff --name-only --diff-filter=U | only_removed_files_conflict; then
    echo "merge failed, possibly due to conflicts"
    exit 1
  fi
  git -C "$(git rev-parse --show-toplevel)" rm -q --ignore-unmatch -- "${UPSTREAM_REMOVED_FILES[@]}"
  git commit --no-edit
fi

echo "removing upstream files the fork does not use"
git -C "$(git rev-parse --show-toplevel)" rm -q --ignore-unmatch -- "${UPSTREAM_REMOVED_FILES[@]}"
if ! git diff --cached --quiet; then
  git commit -m "chore: remove upstream files the fork does not use"
fi

echo "regenerating newrelic/docker/docker-compose.yml from merged upstream compose files"
"$(dirname "$0")/update-docker.sh"
if ! git diff --quiet -- newrelic/docker/docker-compose.yml; then
  git add newrelic/docker/docker-compose.yml
  git commit -m "chore: regenerate newrelic/docker/docker-compose.yml"
else
  echo "newrelic/docker/docker-compose.yml already up to date"
fi

echo "$SYNC_TAG" > "$UPSTREAM_SYNC_TAG_PATH"
git add "$UPSTREAM_SYNC_TAG_PATH"
git commit -m "chore: record upstream sync tag $SYNC_TAG"

echo "pushing merge branch to origin"
git push -u origin chore/sync-upstream_$TS

gh pr create --head $REPO_OWNER:chore/sync-upstream_$TS \
  --title "chore: sync with $DISPLAY_MERGE_BASE on $TS_FULL" \
  --body "This PR was generated on $TS_FULL by merge-upstream.sh to sync the $TARGET_REPO main branch with $DISPLAY_MERGE_BASE." \
  --base main \
  --repo $TARGET_REPO

if [ $? -ne 0 ]; then
  echo "create pull request against $TARGET_REPO failed"
  exit 1
else
  echo "pull request for merged changes created successfully against $TARGET_REPO"
fi

echo "merge completed successfully"
