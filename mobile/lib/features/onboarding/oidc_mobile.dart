import '../../core/server_url.dart';

/// Custom URL scheme registered in AndroidManifest.xml for the OIDC callback.
const String oidcCallbackScheme = 'dnd';

/// Host of the app callback URI (`dnd://auth`).
const String oidcCallbackHost = 'auth';

/// Server path that starts the OIDC Authorization Code + PKCE flow.
const String oidcLoginPath = '/api/auth/oidc/login';

/// Builds the login URL the system browser / Custom Tab opens. The `mobile=1`
/// marker tells the backend to hand the result back through the `dnd://auth`
/// redirect instead of issuing a browser session cookie.
String buildMobileOidcLoginUrl(
  String serverUrl, {
  String path = oidcLoginPath,
}) {
  final base = normalizeServerUrl(serverUrl);
  final separator = path.contains('?') ? '&' : '?';
  return '$base$path${separator}mobile=1';
}

class OidcLoginException implements Exception {
  final String message;
  const OidcLoginException(this.message);
  @override
  String toString() => message;
}

String oidcErrorMessage(String code) {
  switch (code) {
    case 'oidc_expired':
      return 'OIDC login expired. Please try again.';
    case 'oidc_state':
    case 'oidc_nonce':
    case 'oidc_provider':
    case 'oidc_exchange':
    case 'oidc_token':
    case 'oidc_verify':
    case 'oidc_claims':
      return 'OIDC login could not be verified. Please try again.';
    case 'oidc_email':
      return 'Your OIDC account needs a verified email address.';
    case 'oidc_handoff':
      return 'OIDC login could not be handed to the app. Please try again.';
    case '':
      return 'OIDC login failed. Please try again.';
    default:
      return 'OIDC login failed ($code).';
  }
}

/// Validates the callback URI and returns the one-time exchange code.
///
/// Throws [OidcLoginException] with a user-facing message for wrong scheme or
/// host, an `error` query parameter from the backend, or a missing code.
String parseOidcCallback(String callbackUrl) {
  final uri = Uri.tryParse(callbackUrl);
  if (uri == null ||
      uri.scheme != oidcCallbackScheme ||
      uri.host != oidcCallbackHost) {
    throw const OidcLoginException(
      'OIDC login returned an unexpected response. Please try again.',
    );
  }
  if (uri.queryParameters.containsKey('error')) {
    throw OidcLoginException(
      oidcErrorMessage(uri.queryParameters['error'] ?? ''),
    );
  }
  final code = uri.queryParameters['code'];
  if (code == null || code.isEmpty) {
    throw const OidcLoginException('OIDC login did not return a code.');
  }
  return code;
}
