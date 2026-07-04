import 'package:flutter_test/flutter_test.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:logging/logging.dart';

void main() {
  tearDown(resetAppLoggingForTest);

  test('formatAppLogLabel uses root and module prefixes', () {
    expect(formatAppLogLabelForTest('1zTrip'), '[1zTrip]');
    expect(formatAppLogLabelForTest('Auth'), '[1zTrip][Auth]');
  });

  test('logAppError emits code title and raw error through logging', () {
    final records = <LogRecord>[];
    Logger.root.onRecord.listen(records.add);
    hierarchicalLoggingEnabled = true;
    Logger.root.level = Level.ALL;

    logAppError(
      const AppError(
        code: '60001',
        title: 'LLM',
        message: 'user',
        rawError: 'backend detail',
      ),
      module: 'Chat',
    );

    expect(records, isNotEmpty);
    expect(records.last.loggerName, 'Chat');
    expect(records.last.message, contains('60001'));
    expect(records.last.message, contains('backend detail'));
  });
}
