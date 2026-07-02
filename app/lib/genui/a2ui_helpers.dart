import 'dart:convert';

import 'package:genui/genui.dart';

const genuiToolName = 'genui_tool';

String stripA2uiJsonBlocks(String content) {
  var sanitized = content;
  final fencedJsonPattern = RegExp(
    r'```(?:json)?\s*([\s\S]*?)\s*```',
    caseSensitive: false,
  );

  sanitized = sanitized.replaceAllMapped(fencedJsonPattern, (match) {
    final jsonText = match.group(1)?.trim() ?? '';
    return isA2uiJson(jsonText) ? '' : match.group(0)!;
  });

  return sanitized.replaceAll(RegExp(r'\n{3,}'), '\n\n').trim();
}

bool isA2uiJson(String value) {
  try {
    final decoded = jsonDecode(value);
    if (decoded is Map<String, dynamic>) {
      return isA2uiJsonMap(decoded);
    }
    if (decoded is List) {
      return decoded.any((item) {
        return item is Map<String, dynamic> && isA2uiJsonMap(item);
      });
    }
  } catch (_) {
    return false;
  }
  return false;
}

bool isA2uiJsonMap(Map<String, dynamic> json) {
  return json['version'] == 'v0.9' &&
      (json.containsKey('createSurface') ||
          json.containsKey('updateComponents') ||
          json.containsKey('updateDataModel') ||
          json.containsKey('deleteSurface'));
}

List<A2uiMessage> parseA2uiMessages(String value) {
  try {
    final decoded = jsonDecode(value);
    if (decoded is Map<String, dynamic>) {
      return [A2uiMessage.fromJson(_normalizeA2uiMap(decoded))];
    }
    if (decoded is List) {
      return [
        for (final item in decoded)
          if (item is Map<String, dynamic>)
            A2uiMessage.fromJson(_normalizeA2uiMap(item)),
      ];
    }
  } catch (_) {
    return const [];
  }
  return const [];
}

A2uiMessage? a2uiMessageFromToolCall(String name, String arguments) {
  try {
    if (name == genuiToolName) {
      final messages = parseA2uiMessages(arguments);
      return messages.isEmpty ? null : messages.first;
    }

    if (_legacyA2uiToolNames.contains(name)) {
      final args = jsonDecode(arguments);
      if (args is Map<String, dynamic>) {
        return A2uiMessage.fromJson({'version': 'v0.9', name: args});
      }
    }
  } catch (_) {
    return null;
  }
  return null;
}

Map<String, dynamic> _normalizeA2uiMap(Map<String, dynamic> json) {
  final message = json['message'];
  if (message is Map<String, dynamic>) {
    return message;
  }
  return json;
}

const _legacyA2uiToolNames = {
  'createSurface',
  'updateComponents',
  'updateDataModel',
  'deleteSurface',
};
