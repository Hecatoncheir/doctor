// This is a generated file - do not edit.
//
// Generated from desktop.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:async' as $async;
import 'dart:core' as $core;

import 'package:grpc/service_api.dart' as $grpc;
import 'package:protobuf/protobuf.dart' as $pb;

import 'desktop.pb.dart' as $0;

export 'desktop.pb.dart';

/// Все методы доступны только в локальном сеансе пользователя.
@$pb.GrpcServiceName('doctor.desktop.v1.Desktop')
class DesktopClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  DesktopClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.AppearanceSettings> appearance(
    $0.AppearanceRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$appearance, request, options: options);
  }

  $grpc.ResponseStream<$0.Event> watch(
    $0.Cursor request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(_$watch, $async.Stream.fromIterable([request]),
        options: options);
  }

  $grpc.ResponseFuture<$0.Ack> publish(
    $0.Event request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$publish, request, options: options);
  }

  $grpc.ResponseStream<$0.Reading> check(
    $0.CheckRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(_$check, $async.Stream.fromIterable([request]),
        options: options);
  }

  // method descriptors

  static final _$appearance =
      $grpc.ClientMethod<$0.AppearanceRequest, $0.AppearanceSettings>(
          '/doctor.desktop.v1.Desktop/Appearance',
          ($0.AppearanceRequest value) => value.writeToBuffer(),
          $0.AppearanceSettings.fromBuffer);
  static final _$watch = $grpc.ClientMethod<$0.Cursor, $0.Event>(
      '/doctor.desktop.v1.Desktop/Watch',
      ($0.Cursor value) => value.writeToBuffer(),
      $0.Event.fromBuffer);
  static final _$publish = $grpc.ClientMethod<$0.Event, $0.Ack>(
      '/doctor.desktop.v1.Desktop/Publish',
      ($0.Event value) => value.writeToBuffer(),
      $0.Ack.fromBuffer);
  static final _$check = $grpc.ClientMethod<$0.CheckRequest, $0.Reading>(
      '/doctor.desktop.v1.Desktop/Check',
      ($0.CheckRequest value) => value.writeToBuffer(),
      $0.Reading.fromBuffer);
}

@$pb.GrpcServiceName('doctor.desktop.v1.Desktop')
abstract class DesktopServiceBase extends $grpc.Service {
  $core.String get $name => 'doctor.desktop.v1.Desktop';

  DesktopServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.AppearanceRequest, $0.AppearanceSettings>(
        'Appearance',
        appearance_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.AppearanceRequest.fromBuffer(value),
        ($0.AppearanceSettings value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.Cursor, $0.Event>(
        'Watch',
        watch_Pre,
        false,
        true,
        ($core.List<$core.int> value) => $0.Cursor.fromBuffer(value),
        ($0.Event value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.Event, $0.Ack>(
        'Publish',
        publish_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.Event.fromBuffer(value),
        ($0.Ack value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CheckRequest, $0.Reading>(
        'Check',
        check_Pre,
        false,
        true,
        ($core.List<$core.int> value) => $0.CheckRequest.fromBuffer(value),
        ($0.Reading value) => value.writeToBuffer()));
  }

  $async.Future<$0.AppearanceSettings> appearance_Pre($grpc.ServiceCall $call,
      $async.Future<$0.AppearanceRequest> $request) async {
    return appearance($call, await $request);
  }

  $async.Future<$0.AppearanceSettings> appearance(
      $grpc.ServiceCall call, $0.AppearanceRequest request);

  $async.Stream<$0.Event> watch_Pre(
      $grpc.ServiceCall $call, $async.Future<$0.Cursor> $request) async* {
    yield* watch($call, await $request);
  }

  $async.Stream<$0.Event> watch($grpc.ServiceCall call, $0.Cursor request);

  $async.Future<$0.Ack> publish_Pre(
      $grpc.ServiceCall $call, $async.Future<$0.Event> $request) async {
    return publish($call, await $request);
  }

  $async.Future<$0.Ack> publish($grpc.ServiceCall call, $0.Event request);

  $async.Stream<$0.Reading> check_Pre(
      $grpc.ServiceCall $call, $async.Future<$0.CheckRequest> $request) async* {
    yield* check($call, await $request);
  }

  $async.Stream<$0.Reading> check(
      $grpc.ServiceCall call, $0.CheckRequest request);
}
