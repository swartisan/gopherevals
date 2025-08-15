# Release Process

This document describes the release process for GopherEvals.

## Release Types

- **Major Release** (v2.0.0): Breaking changes
- **Minor Release** (v1.1.0): New features, backwards compatible
- **Patch Release** (v1.0.1): Bug fixes only

## Release Schedule

- **Patch releases**: As needed for critical fixes
- **Minor releases**: Monthly (first Tuesday)
- **Major releases**: Annually or as needed

## Release Process

### 1. Preparation

```bash
# Ensure you're on main branch
git checkout main
git pull origin main

# Run all tests
go test ./...

# Run benchmarks
go test -bench=. ./...

# Check code quality
golangci-lint run
```

### 2. Update Version

Update version in:
- `version.go` or wherever version is defined
- `README.md` badges and installation instructions
- `CHANGELOG.md` with release notes

### 3. Create Release Branch

```bash
# For minor/major releases
git checkout -b release/v1.1.0

# For patch releases
git checkout -b hotfix/v1.0.1
```

### 4. Update Documentation

- Update CHANGELOG.md with release notes
- Update README.md if needed
- Update migration guide for breaking changes
- Review and update examples

### 5. Testing

Run comprehensive tests:

```bash
# Unit tests
go test -race -cover ./...

# Integration tests
make integration-test

# Build for all platforms
make build-all

# Test Docker build
docker build -t gopherevals:test .
```

### 6. Create Pull Request

```bash
git add .
git commit -m "chore: prepare release v1.1.0"
git push origin release/v1.1.0
```

Create PR and get approval from maintainers.

### 7. Merge and Tag

After PR approval:

```bash
git checkout main
git pull origin main
git tag -a v1.1.0 -m "Release v1.1.0"
git push origin v1.1.0
```

### 8. GitHub Release

1. Go to GitHub Releases
2. Click "Create a new release"
3. Select the tag
4. Title: "v1.1.0 - Feature Name"
5. Add release notes from CHANGELOG.md
6. Attach binaries if applicable
7. Publish release

### 9. Post-Release

```bash
# Update version for next development
git checkout -b post-release-v1.1.0
# Update version to v1.2.0-dev
git commit -m "chore: begin v1.2.0 development"
git push origin post-release-v1.1.0
```

## Release Checklist

### Pre-release
- [ ] All tests passing
- [ ] Benchmarks show no regression
- [ ] Documentation updated
- [ ] CHANGELOG.md updated
- [ ] Version numbers updated
- [ ] Security scan completed
- [ ] Dependencies updated

### Release
- [ ] Release branch created
- [ ] PR reviewed and approved
- [ ] Tag created and pushed
- [ ] GitHub release published
- [ ] Binaries uploaded

### Post-release
- [ ] Docker images published
- [ ] Documentation site updated
- [ ] Blog post published (for minor/major)
- [ ] Social media announcement
- [ ] Newsletter sent (for minor/major)

## Version Numbering

We follow [Semantic Versioning](https://semver.org/):

```
MAJOR.MINOR.PATCH
```

- **MAJOR**: Incompatible API changes
- **MINOR**: New functionality, backwards compatible
- **PATCH**: Bug fixes, backwards compatible

### Pre-release Versions

```
v1.0.0-alpha.1
v1.0.0-beta.1
v1.0.0-rc.1
```

## Release Notes Template

```markdown
## [Version] - YYYY-MM-DD

### Highlights
- Major feature or improvement
- Performance enhancement
- Important fix

### Added
- New feature X
- New evaluator Y

### Changed
- Improved Z performance by 30%
- Updated dependency A to v2.0

### Fixed
- Fixed issue #123: Description
- Fixed memory leak in component B

### Deprecated
- Deprecated old API method

### Removed
- Removed unused feature

### Security
- Fixed security vulnerability CVE-XXXX

### Contributors
Thanks to @user1, @user2 for contributions!
```

## Emergency Hotfix Process

For critical security issues or bugs:

1. Create hotfix branch from affected version tag
2. Apply minimal fix
3. Fast-track testing and review
4. Release as patch version
5. Merge fix to main and all affected branches

```bash
# Create hotfix from tag
git checkout -b hotfix/v1.0.1 v1.0.0

# Apply fix
git add .
git commit -m "fix: critical security issue"

# Tag and release
git tag -a v1.0.1 -m "Hotfix v1.0.1"
git push origin v1.0.1
```

## Binary Distribution

### Platforms to Build

- Linux: amd64, arm64
- macOS: amd64, arm64
- Windows: amd64

### Build Commands

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o gopherevals-linux-amd64
GOOS=linux GOARCH=arm64 go build -o gopherevals-linux-arm64

# macOS
GOOS=darwin GOARCH=amd64 go build -o gopherevals-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -o gopherevals-darwin-arm64

# Windows
GOOS=windows GOARCH=amd64 go build -o gopherevals-windows-amd64.exe
```

## Docker Release

```bash
# Build and tag
docker build -t swartisan/gopherevals:v1.1.0 .
docker tag swartisan/gopherevals:v1.1.0 swartisan/gopherevals:latest

# Push to registry
docker push swartisan/gopherevals:v1.1.0
docker push swartisan/gopherevals:latest
```

## Communication

### Internal
- Notify maintainers team
- Update internal documentation

### External
- GitHub Release
- Blog post (minor/major releases)
- Twitter announcement
- Newsletter (minor/major releases)
- Discord/Slack announcement

## Rollback Process

If a release has critical issues:

1. Document the issue
2. Decide on rollback vs hotfix
3. If rollback:
   - Mark release as pre-release on GitHub
   - Publish security advisory if needed
   - Communicate to users
4. Prepare fix for next release