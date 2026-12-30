import 'package:fenlow_api_client/fenlow_api_client.dart';

import '../../core/fenlow_session.dart';

class CustomerSecurityActions {
  CustomerSecurityActions(this.session);

  final FenlowSession session;

  Future<CustomerSecurity> load() async =>
      (await session.client.getDefaultApi().getV1AuthSecurity()).data!;

  Future<String> beginAuthenticator(String password) async {
    final response = await session.client
        .getDefaultApi()
        .postV1AuthSecurityAuthenticatorBegin(
          postV1AuthSecurityAuthenticatorBeginRequest:
              PostV1AuthSecurityAuthenticatorBeginRequest(
                (b) => b
                  ..password = password
                  ..proof = '',
              ),
        );
    return response.data!.uri;
  }

  Future<void> confirmAuthenticator(String code) async {
    await session.client.getDefaultApi().postV1AuthSecurityAuthenticatorConfirm(
      postV1AuthSecurityAuthenticatorConfirmRequest:
          PostV1AuthSecurityAuthenticatorConfirmRequest((b) => b..code = code),
    );
  }

  Future<void> disableAuthenticator(String password, String code) async {
    await session.client.getDefaultApi().postV1AuthSecurityAuthenticatorDisable(
      postV1AuthSecurityAuthenticatorDisableRequest:
          PostV1AuthSecurityAuthenticatorDisableRequest(
            (b) => b
              ..password = password
              ..code = code
              ..proof = '',
          ),
    );
  }

  Future<void> changePassword(String password, String next, String code) async {
    await session.client.getDefaultApi().postV1AuthSecurityPassword(
      postV1AuthSecurityPasswordRequest: PostV1AuthSecurityPasswordRequest(
        (b) => b
          ..password = password
          ..nextPassword = next
          ..code = code
          ..proof = '',
      ),
    );
  }
}
