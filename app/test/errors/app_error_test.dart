import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:f_1ztrip/errors/app_error.dart';

void main() {
  test('uses backend errcode from Dio JSON envelope', () {
    final error = DioException(
      requestOptions: RequestOptions(path: '/v1/chat/completions'),
      response: Response(
        requestOptions: RequestOptions(path: '/v1/chat/completions'),
        statusCode: 502,
        data: {'errcode': 60001, 'errmsg': 'llm service error', 'data': null},
      ),
    );

    final appError = AppError.from(error, area: 'CHAT-SEND');

    expect(appError.code, '60001');
    expect(appError.message, contains('API Key'));
    expect(appError.userMessage, isNot(contains('60001')));
    expect(appError.userMessage, isNot(contains('llm service error')));
  });

  test('does not expose unmapped backend messages to the UI', () {
    final error = DioException(
      requestOptions: RequestOptions(path: '/agent/conversations'),
      response: Response(
        requestOptions: RequestOptions(path: '/agent/conversations'),
        statusCode: 400,
        data: {
          'errcode': 49999,
          'errmsg': 'internal planner stack trace leaked',
          'data': null,
        },
      ),
    );

    final appError = AppError.from(
      error,
      area: 'CONV-LIST',
      fallbackMessage: '暂时无法加载会话列表，请稍后重试。',
    );

    expect(appError.userMessage, '暂时无法加载会话列表，请稍后重试。');
    expect(appError.userMessage, isNot(contains('49999')));
    expect(appError.userMessage, isNot(contains('stack trace')));
  });
}
