import 'package:fenlow_api_client/fenlow_api_client.dart';

import 'fenlow_session.dart';

extension NativeRegistration on FenlowSession {
  Future<void> registerAccount(
    String name,
    String email,
    String password,
  ) async {
    await client.getDefaultApi().register(
      registerRequest: RegisterRequest(
        (request) => request
          ..name = name
          ..email = email
          ..password = password,
      ),
    );
  }

  Future<void> verifyAccountEmail(String email, String code) async {
    await client.getDefaultApi().verifyEmailCode(
      emailCodeRequest: EmailCodeRequest(
        (request) => request
          ..email = email
          ..code = code,
      ),
    );
  }

  Future<void> resendAccountVerification(String email) async {
    await client.getDefaultApi().resendVerification(
      passwordResetRequest: PasswordResetRequest(
        (request) => request..email = email,
      ),
    );
  }
}

extension NativePasswordRecovery on FenlowSession {
  Future<void> requestAccountRecovery(String email) async {
    await client.getDefaultApi().requestPasswordReset(
      passwordResetRequest: PasswordResetRequest(
        (request) => request..email = email,
      ),
    );
  }
}
