// This is a generated file - do not edit.
//
// Generated from desktop.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use cursorDescriptor instead')
const Cursor$json = {
  '1': 'Cursor',
  '2': [
    {'1': 'instance', '3': 1, '4': 1, '5': 9, '10': 'instance'},
    {'1': 'after', '3': 2, '4': 1, '5': 3, '10': 'after'},
  ],
};

/// Descriptor for `Cursor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cursorDescriptor = $convert.base64Decode(
    'CgZDdXJzb3ISGgoIaW5zdGFuY2UYASABKAlSCGluc3RhbmNlEhQKBWFmdGVyGAIgASgDUgVhZn'
    'Rlcg==');

@$core.Deprecated('Use ackDescriptor instead')
const Ack$json = {
  '1': 'Ack',
};

/// Descriptor for `Ack`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List ackDescriptor = $convert.base64Decode('CgNBY2s=');

@$core.Deprecated('Use eventDescriptor instead')
const Event$json = {
  '1': 'Event',
  '2': [
    {'1': 'instance', '3': 1, '4': 1, '5': 9, '10': 'instance'},
    {'1': 'sequence', '3': 2, '4': 1, '5': 3, '10': 'sequence'},
    {'1': 'unix_ms', '3': 3, '4': 1, '5': 3, '10': 'unixMs'},
    {'1': 'session', '3': 4, '4': 1, '5': 9, '10': 'session'},
    {'1': 'operation', '3': 5, '4': 1, '5': 9, '10': 'operation'},
    {'1': 'tool', '3': 6, '4': 1, '5': 9, '10': 'tool'},
    {
      '1': 'phase',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.doctor.desktop.v1.Event.Phase',
      '10': 'phase'
    },
    {'1': 'target', '3': 8, '4': 1, '5': 9, '10': 'target'},
    {'1': 'plan_id', '3': 9, '4': 1, '5': 9, '10': 'planId'},
    {'1': 'risk', '3': 10, '4': 1, '5': 9, '10': 'risk'},
    {'1': 'rights', '3': 11, '4': 1, '5': 9, '10': 'rights'},
    {'1': 'status', '3': 12, '4': 1, '5': 9, '10': 'status'},
    {'1': 'count', '3': 13, '4': 1, '5': 5, '10': 'count'},
    {
      '1': 'reading',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.doctor.desktop.v1.Reading',
      '10': 'reading'
    },
    {'1': 'summary', '3': 15, '4': 3, '5': 9, '10': 'summary'},
    {'1': 'replayed', '3': 16, '4': 1, '5': 8, '10': 'replayed'},
    {
      '1': 'catalog',
      '3': 17,
      '4': 3,
      '5': 11,
      '6': '.doctor.desktop.v1.Reading',
      '10': 'catalog'
    },
  ],
  '4': [Event_Phase$json],
};

@$core.Deprecated('Use eventDescriptor instead')
const Event_Phase$json = {
  '1': 'Phase',
  '2': [
    {'1': 'UNSPECIFIED', '2': 0},
    {'1': 'STARTED', '2': 1},
    {'1': 'PROGRESS', '2': 2},
    {'1': 'AWAITING', '2': 3},
    {'1': 'COMPLETED', '2': 4},
    {'1': 'FAILED', '2': 5},
    {'1': 'CANCELLED', '2': 6},
    {'1': 'EXPIRED', '2': 7},
    {'1': 'REPLACED', '2': 8},
    {'1': 'GAP', '2': 9},
    {'1': 'READY', '2': 10},
  ],
};

/// Descriptor for `Event`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List eventDescriptor = $convert.base64Decode(
    'CgVFdmVudBIaCghpbnN0YW5jZRgBIAEoCVIIaW5zdGFuY2USGgoIc2VxdWVuY2UYAiABKANSCH'
    'NlcXVlbmNlEhcKB3VuaXhfbXMYAyABKANSBnVuaXhNcxIYCgdzZXNzaW9uGAQgASgJUgdzZXNz'
    'aW9uEhwKCW9wZXJhdGlvbhgFIAEoCVIJb3BlcmF0aW9uEhIKBHRvb2wYBiABKAlSBHRvb2wSNA'
    'oFcGhhc2UYByABKA4yHi5kb2N0b3IuZGVza3RvcC52MS5FdmVudC5QaGFzZVIFcGhhc2USFgoG'
    'dGFyZ2V0GAggASgJUgZ0YXJnZXQSFwoHcGxhbl9pZBgJIAEoCVIGcGxhbklkEhIKBHJpc2sYCi'
    'ABKAlSBHJpc2sSFgoGcmlnaHRzGAsgASgJUgZyaWdodHMSFgoGc3RhdHVzGAwgASgJUgZzdGF0'
    'dXMSFAoFY291bnQYDSABKAVSBWNvdW50EjQKB3JlYWRpbmcYDiABKAsyGi5kb2N0b3IuZGVza3'
    'RvcC52MS5SZWFkaW5nUgdyZWFkaW5nEhgKB3N1bW1hcnkYDyADKAlSB3N1bW1hcnkSGgoIcmVw'
    'bGF5ZWQYECABKAhSCHJlcGxheWVkEjQKB2NhdGFsb2cYESADKAsyGi5kb2N0b3IuZGVza3RvcC'
    '52MS5SZWFkaW5nUgdjYXRhbG9nIpoBCgVQaGFzZRIPCgtVTlNQRUNJRklFRBAAEgsKB1NUQVJU'
    'RUQQARIMCghQUk9HUkVTUxACEgwKCEFXQUlUSU5HEAMSDQoJQ09NUExFVEVEEAQSCgoGRkFJTE'
    'VEEAUSDQoJQ0FOQ0VMTEVEEAYSCwoHRVhQSVJFRBAHEgwKCFJFUExBQ0VEEAgSBwoDR0FQEAkS'
    'CQoFUkVBRFkQCg==');

@$core.Deprecated('Use checkRequestDescriptor instead')
const CheckRequest$json = {
  '1': 'CheckRequest',
  '2': [
    {'1': 'target', '3': 1, '4': 1, '5': 9, '10': 'target'},
    {'1': 'live', '3': 2, '4': 1, '5': 8, '10': 'live'},
    {'1': 'group', '3': 3, '4': 1, '5': 8, '10': 'group'},
  ],
};

/// Descriptor for `CheckRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List checkRequestDescriptor = $convert.base64Decode(
    'CgxDaGVja1JlcXVlc3QSFgoGdGFyZ2V0GAEgASgJUgZ0YXJnZXQSEgoEbGl2ZRgCIAEoCFIEbG'
    'l2ZRIUCgVncm91cBgDIAEoCFIFZ3JvdXA=');

@$core.Deprecated('Use readingDescriptor instead')
const Reading$json = {
  '1': 'Reading',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'status', '3': 3, '4': 1, '5': 9, '10': 'status'},
    {'1': 'message', '3': 4, '4': 1, '5': 9, '10': 'message'},
    {'1': 'details', '3': 5, '4': 3, '5': 9, '10': 'details'},
    {
      '1': 'metrics',
      '3': 6,
      '4': 3,
      '5': 11,
      '6': '.doctor.desktop.v1.Metric',
      '10': 'metrics'
    },
    {
      '1': 'used_percent',
      '3': 7,
      '4': 1,
      '5': 1,
      '9': 0,
      '10': 'usedPercent',
      '17': true
    },
    {'1': 'interval_seconds', '3': 8, '4': 1, '5': 5, '10': 'intervalSeconds'},
    {'1': 'unix_ms', '3': 9, '4': 1, '5': 3, '10': 'unixMs'},
    {'1': 'group_name', '3': 10, '4': 1, '5': 9, '10': 'groupName'},
  ],
  '8': [
    {'1': '_used_percent'},
  ],
};

/// Descriptor for `Reading`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List readingDescriptor = $convert.base64Decode(
    'CgdSZWFkaW5nEg4KAmlkGAEgASgJUgJpZBISCgRuYW1lGAIgASgJUgRuYW1lEhYKBnN0YXR1cx'
    'gDIAEoCVIGc3RhdHVzEhgKB21lc3NhZ2UYBCABKAlSB21lc3NhZ2USGAoHZGV0YWlscxgFIAMo'
    'CVIHZGV0YWlscxIzCgdtZXRyaWNzGAYgAygLMhkuZG9jdG9yLmRlc2t0b3AudjEuTWV0cmljUg'
    'dtZXRyaWNzEiYKDHVzZWRfcGVyY2VudBgHIAEoAUgAUgt1c2VkUGVyY2VudIgBARIpChBpbnRl'
    'cnZhbF9zZWNvbmRzGAggASgFUg9pbnRlcnZhbFNlY29uZHMSFwoHdW5peF9tcxgJIAEoA1IGdW'
    '5peE1zEh0KCmdyb3VwX25hbWUYCiABKAlSCWdyb3VwTmFtZUIPCg1fdXNlZF9wZXJjZW50');

@$core.Deprecated('Use metricDescriptor instead')
const Metric$json = {
  '1': 'Metric',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'label', '3': 2, '4': 1, '5': 9, '10': 'label'},
    {'1': 'value', '3': 3, '4': 1, '5': 1, '10': 'value'},
    {'1': 'unit', '3': 4, '4': 1, '5': 9, '10': 'unit'},
  ],
};

/// Descriptor for `Metric`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List metricDescriptor = $convert.base64Decode(
    'CgZNZXRyaWMSEAoDa2V5GAEgASgJUgNrZXkSFAoFbGFiZWwYAiABKAlSBWxhYmVsEhQKBXZhbH'
    'VlGAMgASgBUgV2YWx1ZRISCgR1bml0GAQgASgJUgR1bml0');

@$core.Deprecated('Use appearanceRequestDescriptor instead')
const AppearanceRequest$json = {
  '1': 'AppearanceRequest',
  '2': [
    {'1': 'owner', '3': 1, '4': 1, '5': 9, '10': 'owner'},
    {'1': 'language', '3': 2, '4': 1, '5': 9, '10': 'language'},
    {'1': 'theme', '3': 3, '4': 1, '5': 9, '10': 'theme'},
    {'1': 'mode', '3': 4, '4': 1, '5': 9, '10': 'mode'},
  ],
};

/// Descriptor for `AppearanceRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List appearanceRequestDescriptor = $convert.base64Decode(
    'ChFBcHBlYXJhbmNlUmVxdWVzdBIUCgVvd25lchgBIAEoCVIFb3duZXISGgoIbGFuZ3VhZ2UYAi'
    'ABKAlSCGxhbmd1YWdlEhQKBXRoZW1lGAMgASgJUgV0aGVtZRISCgRtb2RlGAQgASgJUgRtb2Rl');

@$core.Deprecated('Use appearanceSettingsDescriptor instead')
const AppearanceSettings$json = {
  '1': 'AppearanceSettings',
  '2': [
    {'1': 'language', '3': 1, '4': 1, '5': 9, '10': 'language'},
    {'1': 'theme', '3': 2, '4': 1, '5': 9, '10': 'theme'},
    {'1': 'mode', '3': 3, '4': 1, '5': 9, '10': 'mode'},
    {
      '1': 'languages',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.doctor.desktop.v1.AppearanceSettings.LanguagesEntry',
      '10': 'languages'
    },
    {
      '1': 'themes',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.doctor.desktop.v1.AppearanceSettings.ThemesEntry',
      '10': 'themes'
    },
    {
      '1': 'colors',
      '3': 6,
      '4': 3,
      '5': 11,
      '6': '.doctor.desktop.v1.AppearanceSettings.ColorsEntry',
      '10': 'colors'
    },
    {
      '1': 'messages',
      '3': 7,
      '4': 3,
      '5': 11,
      '6': '.doctor.desktop.v1.AppearanceSettings.MessagesEntry',
      '10': 'messages'
    },
    {'1': 'warnings', '3': 8, '4': 3, '5': 9, '10': 'warnings'},
  ],
  '3': [
    AppearanceSettings_LanguagesEntry$json,
    AppearanceSettings_ThemesEntry$json,
    AppearanceSettings_ColorsEntry$json,
    AppearanceSettings_MessagesEntry$json
  ],
};

@$core.Deprecated('Use appearanceSettingsDescriptor instead')
const AppearanceSettings_LanguagesEntry$json = {
  '1': 'LanguagesEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
  ],
  '7': {'7': true},
};

@$core.Deprecated('Use appearanceSettingsDescriptor instead')
const AppearanceSettings_ThemesEntry$json = {
  '1': 'ThemesEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
  ],
  '7': {'7': true},
};

@$core.Deprecated('Use appearanceSettingsDescriptor instead')
const AppearanceSettings_ColorsEntry$json = {
  '1': 'ColorsEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
  ],
  '7': {'7': true},
};

@$core.Deprecated('Use appearanceSettingsDescriptor instead')
const AppearanceSettings_MessagesEntry$json = {
  '1': 'MessagesEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
  ],
  '7': {'7': true},
};

/// Descriptor for `AppearanceSettings`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List appearanceSettingsDescriptor = $convert.base64Decode(
    'ChJBcHBlYXJhbmNlU2V0dGluZ3MSGgoIbGFuZ3VhZ2UYASABKAlSCGxhbmd1YWdlEhQKBXRoZW'
    '1lGAIgASgJUgV0aGVtZRISCgRtb2RlGAMgASgJUgRtb2RlElIKCWxhbmd1YWdlcxgEIAMoCzI0'
    'LmRvY3Rvci5kZXNrdG9wLnYxLkFwcGVhcmFuY2VTZXR0aW5ncy5MYW5ndWFnZXNFbnRyeVIJbG'
    'FuZ3VhZ2VzEkkKBnRoZW1lcxgFIAMoCzIxLmRvY3Rvci5kZXNrdG9wLnYxLkFwcGVhcmFuY2VT'
    'ZXR0aW5ncy5UaGVtZXNFbnRyeVIGdGhlbWVzEkkKBmNvbG9ycxgGIAMoCzIxLmRvY3Rvci5kZX'
    'NrdG9wLnYxLkFwcGVhcmFuY2VTZXR0aW5ncy5Db2xvcnNFbnRyeVIGY29sb3JzEk8KCG1lc3Nh'
    'Z2VzGAcgAygLMjMuZG9jdG9yLmRlc2t0b3AudjEuQXBwZWFyYW5jZVNldHRpbmdzLk1lc3NhZ2'
    'VzRW50cnlSCG1lc3NhZ2VzEhoKCHdhcm5pbmdzGAggAygJUgh3YXJuaW5ncxo8Cg5MYW5ndWFn'
    'ZXNFbnRyeRIQCgNrZXkYASABKAlSA2tleRIUCgV2YWx1ZRgCIAEoCVIFdmFsdWU6AjgBGjkKC1'
    'RoZW1lc0VudHJ5EhAKA2tleRgBIAEoCVIDa2V5EhQKBXZhbHVlGAIgASgJUgV2YWx1ZToCOAEa'
    'OQoLQ29sb3JzRW50cnkSEAoDa2V5GAEgASgJUgNrZXkSFAoFdmFsdWUYAiABKAlSBXZhbHVlOg'
    'I4ARo7Cg1NZXNzYWdlc0VudHJ5EhAKA2tleRgBIAEoCVIDa2V5EhQKBXZhbHVlGAIgASgJUgV2'
    'YWx1ZToCOAE=');
