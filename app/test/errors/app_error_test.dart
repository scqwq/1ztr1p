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
  });
}
