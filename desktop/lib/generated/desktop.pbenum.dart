// This is a generated file - do not edit.
//
// Generated from desktop.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class Event_Phase extends $pb.ProtobufEnum {
  static const Event_Phase UNSPECIFIED =
      Event_Phase._(0, _omitEnumNames ? '' : 'UNSPECIFIED');
  static const Event_Phase STARTED =
      Event_Phase._(1, _omitEnumNames ? '' : 'STARTED');
  static const Event_Phase PROGRESS =
      Event_Phase._(2, _omitEnumNames ? '' : 'PROGRESS');
  static const Event_Phase AWAITING =
      Event_Phase._(3, _omitEnumNames ? '' : 'AWAITING');
  static const Event_Phase COMPLETED =
      Event_Phase._(4, _omitEnumNames ? '' : 'COMPLETED');
  static const Event_Phase FAILED =
      Event_Phase._(5, _omitEnumNames ? '' : 'FAILED');
  static const Event_Phase CANCELLED =
      Event_Phase._(6, _omitEnumNames ? '' : 'CANCELLED');
  static const Event_Phase EXPIRED =
      Event_Phase._(7, _omitEnumNames ? '' : 'EXPIRED');
  static const Event_Phase REPLACED =
      Event_Phase._(8, _omitEnumNames ? '' : 'REPLACED');
  static const Event_Phase GAP = Event_Phase._(9, _omitEnumNames ? '' : 'GAP');
  static const Event_Phase READY =
      Event_Phase._(10, _omitEnumNames ? '' : 'READY');

  static const $core.List<Event_Phase> values = <Event_Phase>[
    UNSPECIFIED,
    STARTED,
    PROGRESS,
    AWAITING,
    COMPLETED,
    FAILED,
    CANCELLED,
    EXPIRED,
    REPLACED,
    GAP,
    READY,
  ];

  static final $core.List<Event_Phase?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 10);
  static Event_Phase? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const Event_Phase._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
