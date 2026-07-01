import 'package:f_1ztrip/genui/a2ui_helpers.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:genui/genui.dart';

void main() {
  test('stripA2uiJsonBlocks removes fenced A2UI payloads only', () {
    final text = stripA2uiJsonBlocks('''
hello

```json
{"version":"v0.9","createSurface":{"surfaceId":"route","catalogId":"com.1ztrip.travel_catalog"}}
```

```json
{"not":"a2ui"}
```
''');

    expect(text, contains('hello'));
    expect(text, contains('{"not":"a2ui"}'));
    expect(text, isNot(contains('createSurface')));
  });

  test('a2uiMessageFromToolCall parses genui_tool arguments', () {
    final message = a2uiMessageFromToolCall(
      genuiToolName,
      '{"version":"v0.9","deleteSurface":{"surfaceId":"route"}}',
    );

    expect(message, isA<DeleteSurface>());
  });
}
