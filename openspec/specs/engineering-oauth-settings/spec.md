## ADDED Requirements

### Requirement: GitHub PAT configuration in settings
The settings UI SHALL provide an `OAuthSetupSection` component where a tenant admin can enter, save, and revoke a GitHub Personal Access Token (PAT). The PAT SHALL be stored encrypted via `internal/crypto/` and never returned in API responses.

#### Scenario: Admin saves GitHub PAT
- **WHEN** a tenant admin enters a valid GitHub PAT and clicks Save
- **THEN** the PAT is stored encrypted and a success toast is shown

#### Scenario: PAT status shown
- **WHEN** a GitHub PAT is already configured
- **THEN** the settings section shows "Connected" with the token's last-used timestamp and a Revoke button

#### Scenario: Admin revokes GitHub PAT
- **WHEN** a tenant admin clicks Revoke
- **THEN** the stored PAT is deleted and the section shows "Not configured"

#### Scenario: Non-admin cannot access GitHub PAT settings
- **WHEN** a non-admin user views the settings page
- **THEN** the GitHub PAT section is not rendered

### Requirement: Google OAuth connect/disconnect in settings
The settings UI SHALL provide a Google OAuth connect button that initiates the OAuth flow and a disconnect button that revokes the stored refresh token. The connection is per-user (not tenant-wide).

#### Scenario: User connects Google account
- **WHEN** a user clicks "Connect Google Drive"
- **THEN** they are redirected to Google OAuth consent and returned to settings after authorization with a "Connected" status

#### Scenario: User disconnects Google account
- **WHEN** a user clicks "Disconnect"
- **THEN** the stored refresh token is deleted and the section shows "Not connected"

#### Scenario: Connection status shown
- **WHEN** a user has a valid Google OAuth token
- **THEN** the section shows "Connected as <email>" with a Disconnect button
