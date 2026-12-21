//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_import

import 'package:one_of_serializer/any_of_serializer.dart';
import 'package:one_of_serializer/one_of_serializer.dart';
import 'package:built_collection/built_collection.dart';
import 'package:built_value/json_object.dart';
import 'package:built_value/serializer.dart';
import 'package:built_value/standard_json_plugin.dart';
import 'package:built_value/iso_8601_date_time_serializer.dart';
import 'package:fenlow_api_client/src/date_serializer.dart';
import 'package:fenlow_api_client/src/model/date.dart';

import 'package:fenlow_api_client/src/model/error.dart';
import 'package:fenlow_api_client/src/model/invite_request.dart';
import 'package:fenlow_api_client/src/model/login_request.dart';
import 'package:fenlow_api_client/src/model/login_response.dart';
import 'package:fenlow_api_client/src/model/member.dart';
import 'package:fenlow_api_client/src/model/register_request.dart';
import 'package:fenlow_api_client/src/model/registration_response.dart';
import 'package:fenlow_api_client/src/model/role_request.dart';
import 'package:fenlow_api_client/src/model/token_request.dart';
import 'package:fenlow_api_client/src/model/workspace.dart';
import 'package:fenlow_api_client/src/model/workspace_request.dart';

part 'serializers.g.dart';

@SerializersFor([
  Error,
  InviteRequest,
  LoginRequest,
  LoginResponse,
  Member,
  RegisterRequest,
  RegistrationResponse,
  RoleRequest,
  TokenRequest,
  Workspace,
  WorkspaceRequest,
])
Serializers serializers = (_$serializers.toBuilder()
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(Member)]),
        () => ListBuilder<Member>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(Workspace)]),
        () => ListBuilder<Workspace>(),
      )
      ..add(const OneOfSerializer())
      ..add(const AnyOfSerializer())
      ..add(const DateSerializer())
      ..add(Iso8601DateTimeSerializer())
    ).build();

Serializers standardSerializers =
    (serializers.toBuilder()..addPlugin(StandardJsonPlugin())).build();
