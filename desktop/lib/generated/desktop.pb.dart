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

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'desktop.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'desktop.pbenum.dart';

class Cursor extends $pb.GeneratedMessage {
  factory Cursor({
    $core.String? instance,
    $fixnum.Int64? after,
  }) {
    final result = Cursor._();
    if (instance != null) result.instance = instance;
    if (after != null) result.after = after;
    return result;
  }

  Cursor._();

  factory Cursor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Cursor()..mergeFromBuffer(data, registry);
  factory Cursor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Cursor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Cursor',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'doctor.desktop.v1'),
      createEmptyInstance: Cursor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'instance')
    ..aInt64(2, _omitFieldNames ? '' : 'after')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Cursor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Cursor copyWith(void Function(Cursor) updates) =>
      super.copyWith((message) => updates(message as Cursor)) as Cursor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Cursor() / Cursor.new instead')
  static Cursor create() => Cursor._();
  static $pb.GeneratedMessage $_createMessage() => Cursor._();
  @$core.override
  Cursor createEmptyInstance() => Cursor._();
  @$core.pragma('dart2js:noInline')
  static Cursor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Cursor>(Cursor.$_createMessage);
  static Cursor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get instance => $_getSZ(0);
  @$pb.TagNumber(1)
  set instance($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasInstance() => $_has(0);
  @$pb.TagNumber(1)
  void clearInstance() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get after => $_getI64(1);
  @$pb.TagNumber(2)
  set after($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAfter() => $_has(1);
  @$pb.TagNumber(2)
  void clearAfter() => $_clearField(2);
}

class Ack extends $pb.GeneratedMessage {
  factory Ack() => Ack._();

  Ack._();

  factory Ack.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Ack()..mergeFromBuffer(data, registry);
  factory Ack.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Ack()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Ack',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'doctor.desktop.v1'),
      createEmptyInstance: Ack.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Ack clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Ack copyWith(void Function(Ack) updates) =>
      super.copyWith((message) => updates(message as Ack)) as Ack;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Ack() / Ack.new instead')
  static Ack create() => Ack._();
  static $pb.GeneratedMessage $_createMessage() => Ack._();
  @$core.override
  Ack createEmptyInstance() => Ack._();
  @$core.pragma('dart2js:noInline')
  static Ack getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Ack>(Ack.$_createMessage);
  static Ack? _defaultInstance;
}

class Event extends $pb.GeneratedMessage {
  factory Event({
    $core.String? instance,
    $fixnum.Int64? sequence,
    $fixnum.Int64? unixMs,
    $core.String? session,
    $core.String? operation,
    $core.String? tool,
    Event_Phase? phase,
    $core.String? target,
    $core.String? planId,
    $core.String? risk,
    $core.String? rights,
    $core.String? status,
    $core.int? count,
    Reading? reading,
    $core.Iterable<$core.String>? summary,
    $core.bool? replayed,
    $core.Iterable<Reading>? catalog,
  }) {
    final result = Event._();
    if (instance != null) result.instance = instance;
    if (sequence != null) result.sequence = sequence;
    if (unixMs != null) result.unixMs = unixMs;
    if (session != null) result.session = session;
    if (operation != null) result.operation = operation;
    if (tool != null) result.tool = tool;
    if (phase != null) result.phase = phase;
    if (target != null) result.target = target;
    if (planId != null) result.planId = planId;
    if (risk != null) result.risk = risk;
    if (rights != null) result.rights = rights;
    if (status != null) result.status = status;
    if (count != null) result.count = count;
    if (reading != null) result.reading = reading;
    if (summary != null) result.summary.addAll(summary);
    if (replayed != null) result.replayed = replayed;
    if (catalog != null) result.catalog.addAll(catalog);
    return result;
  }

  Event._();

  factory Event.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Event()..mergeFromBuffer(data, registry);
  factory Event.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Event()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Event',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'doctor.desktop.v1'),
      createEmptyInstance: Event.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'instance')
    ..aInt64(2, _omitFieldNames ? '' : 'sequence')
    ..aInt64(3, _omitFieldNames ? '' : 'unixMs')
    ..aOS(4, _omitFieldNames ? '' : 'session')
    ..aOS(5, _omitFieldNames ? '' : 'operation')
    ..aOS(6, _omitFieldNames ? '' : 'tool')
    ..aE<Event_Phase>(7, _omitFieldNames ? '' : 'phase',
        enumValues: Event_Phase.values)
    ..aOS(8, _omitFieldNames ? '' : 'target')
    ..aOS(9, _omitFieldNames ? '' : 'planId')
    ..aOS(10, _omitFieldNames ? '' : 'risk')
    ..aOS(11, _omitFieldNames ? '' : 'rights')
    ..aOS(12, _omitFieldNames ? '' : 'status')
    ..aI(13, _omitFieldNames ? '' : 'count')
    ..aOM<Reading>(14, _omitFieldNames ? '' : 'reading',
        subBuilder: Reading.$_createMessage)
    ..pPS(15, _omitFieldNames ? '' : 'summary')
    ..aOB(16, _omitFieldNames ? '' : 'replayed')
    ..pPM<Reading>(17, _omitFieldNames ? '' : 'catalog',
        subBuilder: Reading.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Event clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Event copyWith(void Function(Event) updates) =>
      super.copyWith((message) => updates(message as Event)) as Event;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Event() / Event.new instead')
  static Event create() => Event._();
  static $pb.GeneratedMessage $_createMessage() => Event._();
  @$core.override
  Event createEmptyInstance() => Event._();
  @$core.pragma('dart2js:noInline')
  static Event getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Event>(Event.$_createMessage);
  static Event? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get instance => $_getSZ(0);
  @$pb.TagNumber(1)
  set instance($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasInstance() => $_has(0);
  @$pb.TagNumber(1)
  void clearInstance() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get sequence => $_getI64(1);
  @$pb.TagNumber(2)
  set sequence($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSequence() => $_has(1);
  @$pb.TagNumber(2)
  void clearSequence() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get unixMs => $_getI64(2);
  @$pb.TagNumber(3)
  set unixMs($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasUnixMs() => $_has(2);
  @$pb.TagNumber(3)
  void clearUnixMs() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get session => $_getSZ(3);
  @$pb.TagNumber(4)
  set session($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSession() => $_has(3);
  @$pb.TagNumber(4)
  void clearSession() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get operation => $_getSZ(4);
  @$pb.TagNumber(5)
  set operation($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasOperation() => $_has(4);
  @$pb.TagNumber(5)
  void clearOperation() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get tool => $_getSZ(5);
  @$pb.TagNumber(6)
  set tool($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTool() => $_has(5);
  @$pb.TagNumber(6)
  void clearTool() => $_clearField(6);

  @$pb.TagNumber(7)
  Event_Phase get phase => $_getN(6);
  @$pb.TagNumber(7)
  set phase(Event_Phase value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasPhase() => $_has(6);
  @$pb.TagNumber(7)
  void clearPhase() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get target => $_getSZ(7);
  @$pb.TagNumber(8)
  set target($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasTarget() => $_has(7);
  @$pb.TagNumber(8)
  void clearTarget() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get planId => $_getSZ(8);
  @$pb.TagNumber(9)
  set planId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasPlanId() => $_has(8);
  @$pb.TagNumber(9)
  void clearPlanId() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get risk => $_getSZ(9);
  @$pb.TagNumber(10)
  set risk($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasRisk() => $_has(9);
  @$pb.TagNumber(10)
  void clearRisk() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get rights => $_getSZ(10);
  @$pb.TagNumber(11)
  set rights($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasRights() => $_has(10);
  @$pb.TagNumber(11)
  void clearRights() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get status => $_getSZ(11);
  @$pb.TagNumber(12)
  set status($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasStatus() => $_has(11);
  @$pb.TagNumber(12)
  void clearStatus() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.int get count => $_getIZ(12);
  @$pb.TagNumber(13)
  set count($core.int value) => $_setSignedInt32(12, value);
  @$pb.TagNumber(13)
  $core.bool hasCount() => $_has(12);
  @$pb.TagNumber(13)
  void clearCount() => $_clearField(13);

  @$pb.TagNumber(14)
  Reading get reading => $_getN(13);
  @$pb.TagNumber(14)
  set reading(Reading value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasReading() => $_has(13);
  @$pb.TagNumber(14)
  void clearReading() => $_clearField(14);
  @$pb.TagNumber(14)
  Reading ensureReading() => $_ensure(13);

  @$pb.TagNumber(15)
  $pb.PbList<$core.String> get summary => $_getList(14);

  @$pb.TagNumber(16)
  $core.bool get replayed => $_getBF(15);
  @$pb.TagNumber(16)
  set replayed($core.bool value) => $_setBool(15, value);
  @$pb.TagNumber(16)
  $core.bool hasReplayed() => $_has(15);
  @$pb.TagNumber(16)
  void clearReplayed() => $_clearField(16);

  @$pb.TagNumber(17)
  $pb.PbList<Reading> get catalog => $_getList(16);
}

class CheckRequest extends $pb.GeneratedMessage {
  factory CheckRequest({
    $core.String? target,
    $core.bool? live,
    $core.bool? group,
  }) {
    final result = CheckRequest._();
    if (target != null) result.target = target;
    if (live != null) result.live = live;
    if (group != null) result.group = group;
    return result;
  }

  CheckRequest._();

  factory CheckRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CheckRequest()..mergeFromBuffer(data, registry);
  factory CheckRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CheckRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CheckRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'doctor.desktop.v1'),
      createEmptyInstance: CheckRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'target')
    ..aOB(2, _omitFieldNames ? '' : 'live')
    ..aOB(3, _omitFieldNames ? '' : 'group')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CheckRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CheckRequest copyWith(void Function(CheckRequest) updates) =>
      super.copyWith((message) => updates(message as CheckRequest))
          as CheckRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CheckRequest() / CheckRequest.new instead')
  static CheckRequest create() => CheckRequest._();
  static $pb.GeneratedMessage $_createMessage() => CheckRequest._();
  @$core.override
  CheckRequest createEmptyInstance() => CheckRequest._();
  @$core.pragma('dart2js:noInline')
  static CheckRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<CheckRequest>(
          CheckRequest.$_createMessage);
  static CheckRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get target => $_getSZ(0);
  @$pb.TagNumber(1)
  set target($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTarget() => $_has(0);
  @$pb.TagNumber(1)
  void clearTarget() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get live => $_getBF(1);
  @$pb.TagNumber(2)
  set live($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLive() => $_has(1);
  @$pb.TagNumber(2)
  void clearLive() => $_clearField(2);

  /// Цель указывает на одну из проверок категории.
  @$pb.TagNumber(3)
  $core.bool get group => $_getBF(2);
  @$pb.TagNumber(3)
  set group($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasGroup() => $_has(2);
  @$pb.TagNumber(3)
  void clearGroup() => $_clearField(3);
}

class Reading extends $pb.GeneratedMessage {
  factory Reading({
    $core.String? id,
    $core.String? name,
    $core.String? status,
    $core.String? message,
    $core.Iterable<$core.String>? details,
    $core.Iterable<Metric>? metrics,
    $core.double? usedPercent,
    $core.int? intervalSeconds,
    $fixnum.Int64? unixMs,
    $core.String? groupName,
  }) {
    final result = Reading._();
    if (id != null) result.id = id;
    if (name != null) result.name = name;
    if (status != null) result.status = status;
    if (message != null) result.message = message;
    if (details != null) result.details.addAll(details);
    if (metrics != null) result.metrics.addAll(metrics);
    if (usedPercent != null) result.usedPercent = usedPercent;
    if (intervalSeconds != null) result.intervalSeconds = intervalSeconds;
    if (unixMs != null) result.unixMs = unixMs;
    if (groupName != null) result.groupName = groupName;
    return result;
  }

  Reading._();

  factory Reading.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Reading()..mergeFromBuffer(data, registry);
  factory Reading.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Reading()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Reading',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'doctor.desktop.v1'),
      createEmptyInstance: Reading.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'status')
    ..aOS(4, _omitFieldNames ? '' : 'message')
    ..pPS(5, _omitFieldNames ? '' : 'details')
    ..pPM<Metric>(6, _omitFieldNames ? '' : 'metrics',
        subBuilder: Metric.$_createMessage)
    ..aD(7, _omitFieldNames ? '' : 'usedPercent')
    ..aI(8, _omitFieldNames ? '' : 'intervalSeconds')
    ..aInt64(9, _omitFieldNames ? '' : 'unixMs')
    ..aOS(10, _omitFieldNames ? '' : 'groupName')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Reading clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Reading copyWith(void Function(Reading) updates) =>
      super.copyWith((message) => updates(message as Reading)) as Reading;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Reading() / Reading.new instead')
  static Reading create() => Reading._();
  static $pb.GeneratedMessage $_createMessage() => Reading._();
  @$core.override
  Reading createEmptyInstance() => Reading._();
  @$core.pragma('dart2js:noInline')
  static Reading getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Reading>(Reading.$_createMessage);
  static Reading? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get status => $_getSZ(2);
  @$pb.TagNumber(3)
  set status($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasStatus() => $_has(2);
  @$pb.TagNumber(3)
  void clearStatus() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get message => $_getSZ(3);
  @$pb.TagNumber(4)
  set message($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMessage() => $_has(3);
  @$pb.TagNumber(4)
  void clearMessage() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get details => $_getList(4);

  @$pb.TagNumber(6)
  $pb.PbList<Metric> get metrics => $_getList(5);

  @$pb.TagNumber(7)
  $core.double get usedPercent => $_getN(6);
  @$pb.TagNumber(7)
  set usedPercent($core.double value) => $_setDouble(6, value);
  @$pb.TagNumber(7)
  $core.bool hasUsedPercent() => $_has(6);
  @$pb.TagNumber(7)
  void clearUsedPercent() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.int get intervalSeconds => $_getIZ(7);
  @$pb.TagNumber(8)
  set intervalSeconds($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasIntervalSeconds() => $_has(7);
  @$pb.TagNumber(8)
  void clearIntervalSeconds() => $_clearField(8);

  @$pb.TagNumber(9)
  $fixnum.Int64 get unixMs => $_getI64(8);
  @$pb.TagNumber(9)
  set unixMs($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasUnixMs() => $_has(8);
  @$pb.TagNumber(9)
  void clearUnixMs() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get groupName => $_getSZ(9);
  @$pb.TagNumber(10)
  set groupName($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasGroupName() => $_has(9);
  @$pb.TagNumber(10)
  void clearGroupName() => $_clearField(10);
}

class Metric extends $pb.GeneratedMessage {
  factory Metric({
    $core.String? key,
    $core.String? label,
    $core.double? value,
    $core.String? unit,
  }) {
    final result = Metric._();
    if (key != null) result.key = key;
    if (label != null) result.label = label;
    if (value != null) result.value = value;
    if (unit != null) result.unit = unit;
    return result;
  }

  Metric._();

  factory Metric.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Metric()..mergeFromBuffer(data, registry);
  factory Metric.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Metric()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Metric',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'doctor.desktop.v1'),
      createEmptyInstance: Metric.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'key')
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aD(3, _omitFieldNames ? '' : 'value')
    ..aOS(4, _omitFieldNames ? '' : 'unit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Metric clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Metric copyWith(void Function(Metric) updates) =>
      super.copyWith((message) => updates(message as Metric)) as Metric;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Metric() / Metric.new instead')
  static Metric create() => Metric._();
  static $pb.GeneratedMessage $_createMessage() => Metric._();
  @$core.override
  Metric createEmptyInstance() => Metric._();
  @$core.pragma('dart2js:noInline')
  static Metric getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Metric>(Metric.$_createMessage);
  static Metric? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get key => $_getSZ(0);
  @$pb.TagNumber(1)
  set key($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasKey() => $_has(0);
  @$pb.TagNumber(1)
  void clearKey() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get label => $_getSZ(1);
  @$pb.TagNumber(2)
  set label($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.double get value => $_getN(2);
  @$pb.TagNumber(3)
  set value($core.double value) => $_setDouble(2, value);
  @$pb.TagNumber(3)
  $core.bool hasValue() => $_has(2);
  @$pb.TagNumber(3)
  void clearValue() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get unit => $_getSZ(3);
  @$pb.TagNumber(4)
  set unit($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUnit() => $_has(3);
  @$pb.TagNumber(4)
  void clearUnit() => $_clearField(4);
}

/// Пустой запрос читает настройки. Изменения принимает только владелец окна.
class AppearanceRequest extends $pb.GeneratedMessage {
  factory AppearanceRequest({
    $core.String? owner,
    $core.String? language,
    $core.String? theme,
    $core.String? mode,
  }) {
    final result = AppearanceRequest._();
    if (owner != null) result.owner = owner;
    if (language != null) result.language = language;
    if (theme != null) result.theme = theme;
    if (mode != null) result.mode = mode;
    return result;
  }

  AppearanceRequest._();

  factory AppearanceRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AppearanceRequest()..mergeFromBuffer(data, registry);
  factory AppearanceRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AppearanceRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AppearanceRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'doctor.desktop.v1'),
      createEmptyInstance: AppearanceRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'owner')
    ..aOS(2, _omitFieldNames ? '' : 'language')
    ..aOS(3, _omitFieldNames ? '' : 'theme')
    ..aOS(4, _omitFieldNames ? '' : 'mode')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AppearanceRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AppearanceRequest copyWith(void Function(AppearanceRequest) updates) =>
      super.copyWith((message) => updates(message as AppearanceRequest))
          as AppearanceRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AppearanceRequest() / AppearanceRequest.new instead')
  static AppearanceRequest create() => AppearanceRequest._();
  static $pb.GeneratedMessage $_createMessage() => AppearanceRequest._();
  @$core.override
  AppearanceRequest createEmptyInstance() => AppearanceRequest._();
  @$core.pragma('dart2js:noInline')
  static AppearanceRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AppearanceRequest>(
          AppearanceRequest.$_createMessage);
  static AppearanceRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get owner => $_getSZ(0);
  @$pb.TagNumber(1)
  set owner($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOwner() => $_has(0);
  @$pb.TagNumber(1)
  void clearOwner() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get language => $_getSZ(1);
  @$pb.TagNumber(2)
  set language($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLanguage() => $_has(1);
  @$pb.TagNumber(2)
  void clearLanguage() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get theme => $_getSZ(2);
  @$pb.TagNumber(3)
  set theme($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTheme() => $_has(2);
  @$pb.TagNumber(3)
  void clearTheme() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get mode => $_getSZ(3);
  @$pb.TagNumber(4)
  set mode($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMode() => $_has(3);
  @$pb.TagNumber(4)
  void clearMode() => $_clearField(4);
}

class AppearanceSettings extends $pb.GeneratedMessage {
  factory AppearanceSettings({
    $core.String? language,
    $core.String? theme,
    $core.String? mode,
    $core.Iterable<$core.MapEntry<$core.String, $core.String>>? languages,
    $core.Iterable<$core.MapEntry<$core.String, $core.String>>? themes,
    $core.Iterable<$core.MapEntry<$core.String, $core.String>>? colors,
    $core.Iterable<$core.MapEntry<$core.String, $core.String>>? messages,
    $core.Iterable<$core.String>? warnings,
  }) {
    final result = AppearanceSettings._();
    if (language != null) result.language = language;
    if (theme != null) result.theme = theme;
    if (mode != null) result.mode = mode;
    if (languages != null) result.languages.addEntries(languages);
    if (themes != null) result.themes.addEntries(themes);
    if (colors != null) result.colors.addEntries(colors);
    if (messages != null) result.messages.addEntries(messages);
    if (warnings != null) result.warnings.addAll(warnings);
    return result;
  }

  AppearanceSettings._();

  factory AppearanceSettings.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AppearanceSettings()..mergeFromBuffer(data, registry);
  factory AppearanceSettings.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AppearanceSettings()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AppearanceSettings',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'doctor.desktop.v1'),
      createEmptyInstance: AppearanceSettings.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'language')
    ..aOS(2, _omitFieldNames ? '' : 'theme')
    ..aOS(3, _omitFieldNames ? '' : 'mode')
    ..m<$core.String, $core.String>(4, _omitFieldNames ? '' : 'languages',
        entryClassName: 'AppearanceSettings.LanguagesEntry',
        keyFieldType: $pb.PbFieldType.OS,
        valueFieldType: $pb.PbFieldType.OS,
        packageName: const $pb.PackageName('doctor.desktop.v1'))
    ..m<$core.String, $core.String>(5, _omitFieldNames ? '' : 'themes',
        entryClassName: 'AppearanceSettings.ThemesEntry',
        keyFieldType: $pb.PbFieldType.OS,
        valueFieldType: $pb.PbFieldType.OS,
        packageName: const $pb.PackageName('doctor.desktop.v1'))
    ..m<$core.String, $core.String>(6, _omitFieldNames ? '' : 'colors',
        entryClassName: 'AppearanceSettings.ColorsEntry',
        keyFieldType: $pb.PbFieldType.OS,
        valueFieldType: $pb.PbFieldType.OS,
        packageName: const $pb.PackageName('doctor.desktop.v1'))
    ..m<$core.String, $core.String>(7, _omitFieldNames ? '' : 'messages',
        entryClassName: 'AppearanceSettings.MessagesEntry',
        keyFieldType: $pb.PbFieldType.OS,
        valueFieldType: $pb.PbFieldType.OS,
        packageName: const $pb.PackageName('doctor.desktop.v1'))
    ..pPS(8, _omitFieldNames ? '' : 'warnings')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AppearanceSettings clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AppearanceSettings copyWith(void Function(AppearanceSettings) updates) =>
      super.copyWith((message) => updates(message as AppearanceSettings))
          as AppearanceSettings;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AppearanceSettings() / AppearanceSettings.new instead')
  static AppearanceSettings create() => AppearanceSettings._();
  static $pb.GeneratedMessage $_createMessage() => AppearanceSettings._();
  @$core.override
  AppearanceSettings createEmptyInstance() => AppearanceSettings._();
  @$core.pragma('dart2js:noInline')
  static AppearanceSettings getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AppearanceSettings>(
          AppearanceSettings.$_createMessage);
  static AppearanceSettings? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get language => $_getSZ(0);
  @$pb.TagNumber(1)
  set language($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLanguage() => $_has(0);
  @$pb.TagNumber(1)
  void clearLanguage() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get theme => $_getSZ(1);
  @$pb.TagNumber(2)
  set theme($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTheme() => $_has(1);
  @$pb.TagNumber(2)
  void clearTheme() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get mode => $_getSZ(2);
  @$pb.TagNumber(3)
  set mode($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMode() => $_has(2);
  @$pb.TagNumber(3)
  void clearMode() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbMap<$core.String, $core.String> get languages => $_getMap(3);

  @$pb.TagNumber(5)
  $pb.PbMap<$core.String, $core.String> get themes => $_getMap(4);

  @$pb.TagNumber(6)
  $pb.PbMap<$core.String, $core.String> get colors => $_getMap(5);

  @$pb.TagNumber(7)
  $pb.PbMap<$core.String, $core.String> get messages => $_getMap(6);

  @$pb.TagNumber(8)
  $pb.PbList<$core.String> get warnings => $_getList(7);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
