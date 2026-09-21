import 'package:flutter/foundation.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:logging/logging.dart';

const String kAppLogPrefix = '[1zTrip]';

bool _appLoggingConfigured = false;

/// Registers console logging in debug builds only. Safe to call multiple times.
void configureAppLogging() {
  if (!kDebugMode || _appLoggingConfigured) {
    return;
  }
  _appLoggingConfigured = true;
  hierarchicalLoggingEnabled = true;
  Logger.root.level = Level.ALL;
  Logger.root.onRecord.listen(_printLogRecord);
}

void _printLogRecord(LogRecord record) {
  final label = _formatLoggerLabel(record.loggerName);
  final line = '$label ${record.level.name}: ${record.message}';
  debugPrint(line);
  final error = record.error;
  if (error != null) {
    debugPrint('$label ${record.level.name} detail: $error');
  }
  final stackTrace = record.stackTrace;
  if (stackTrace != null) {
    debugPrintStack(stackTrace: stackTrace, label: '$label stack');
  }
}

String _formatLoggerLabel(String loggerName) {
  if (loggerName.isEmpty || loggerName == '1zTrip') {
    return kAppLogPrefix;
  }
  return '$kAppLogPrefix[$loggerName]';
}

/// Module-scoped logger. Names appear as `[1zTrip][Module]` in debug output.
class AppLogger {
  AppLogger._(this._logger);

  final Logger _logger;

  static final AppLogger app = AppLogger._(Logger('1zTrip'));

  factory AppLogger.forModule(String module) {
    final name = module.trim();
    if (name.isEmpty) {
      return app;
    }
    return AppLogger._(Logger(name));
  }

  void fine(String message, [Object? error, StackTrace? stackTrace]) {
    _logger.fine(message, error, stackTrace);
  }

  void info(String message, [Object? error, StackTrace? stackTrace]) {
    _logger.info(message, error, stackTrace);
  }

  void warning(String message, [Object? error, StackTrace? stackTrace]) {
    _logger.warning(message, error, stackTrace);
  }

  void severe(String message, [Object? error, StackTrace? stackTrace]) {
    _logger.severe(message, error, stackTrace);
  }
}

/// Logs structured app errors for diagnostics. User-facing copy stays in [AppError].
void logAppError(AppError error, {String module = 'AppError'}) {
  AppLogger.forModule(module).severe(
    '[${error.code}] ${error.title}: ${error.rawError}',
    error.rawError,
    error.stackTrace,
  );
}

@visibleForTesting
String formatAppLogLabelForTest(String loggerName) => _formatLoggerLabel(loggerName);

@visibleForTesting
void resetAppLoggingForTest() {
  _appLoggingConfigured = false;
}
