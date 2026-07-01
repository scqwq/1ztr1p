import 'dart:convert';

import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:f_1ztrip/services/api_error.dart';

class AppError {
  final String code;
  final String title;
  final String message;
  final Object rawError;
  final StackTrace? stackTrace;

  const AppError({
    required this.code,
    required this.title,
    required this.message,
    required this.rawError,
    this.stackTrace,
  });

  String get userMessage => message;

  factory AppError.from(
    Object error, {
    required String area,
    StackTrace? stackTrace,
    String fallbackTitle = '操作失败',
    String fallbackMessage = '请求没有成功，请稍后重试。',
  }) {
    if (error is DioException) {
      return _fromDioException(
        error,
        area: area,
        stackTrace: stackTrace,
        fallbackTitle: fallbackTitle,
        fallbackMessage: fallbackMessage,
      );
    }

    if (error is ApiEnvelopeException) {
      return AppError(
        code: error.errcode.toString(),
        title: fallbackTitle,
        message: _messageForApiError(error, fallbackMessage),
        rawError: error,
        stackTrace: stackTrace,
      );
    }

    if (error is ChatStreamProtocolException) {
      return AppError(
        code: '$area-STREAM',
        title: fallbackTitle,
        message: fallbackMessage,
        rawError: error,
        stackTrace: stackTrace,
      );
    }

    return AppError(
      code: '$area-UNEXPECTED',
      title: fallbackTitle,
      message: fallbackMessage,
      rawError: error,
      stackTrace: stackTrace,
    );
  }

  static String _messageForApiError(
    ApiEnvelopeException error,
    String fallbackMessage,
  ) {
    switch (error.errcode) {
      case 10005:
        return '操作太频繁了，请稍后再试。';
      case 10006:
        return '请求等待时间过长，请稍后重试。';
      case 20003:
        return '当前账号没有权限执行这个操作。';
      case 20004:
        return '用户名或密码不正确，请重新输入。';
      case 20005:
        return '当前账号暂时无法使用，请联系管理员。';
      case 20006:
        return '用户不存在，请检查后重试。';
      case 30000:
      case 30001:
      case 30002:
      case 30003:
      case 30004:
      case 30005:
      case 30006:
        return '填写的信息有误，请检查后重试。';
      case 40001:
      case 40003:
      case 40008:
        return '请求的内容不存在或已经被删除。';
      case 40002:
        return '当前账号没有权限查看这段内容。';
      case 40004:
        return '请输入内容后再试。';
      case 40005:
        return '这段会话已经被删除。';
      case 40006:
        return '标题太长了，请缩短后重试。';
      case 40007:
        return '暂时不支持这种消息类型。';
      case 40009:
        return '助手暂时没有成功响应，请稍后重试。';
      case 40010:
        return '助手正在处理其他任务，请稍后再试。';
      case 60001:
        return '大模型服务返回错误，请检查 API Key、模型名称或稍后重试。';
      case 60002:
        return '大模型服务响应超时，请稍后重试。';
      case 20000:
      case 20001:
      case 20002:
        return '登录状态可能已失效，请退出后重新登录。';
      case 50000:
      case 50001:
      case 50002:
      case 50003:
      case 50004:
        return '服务器暂时无法完成请求，请稍后再试。';
      case 60000:
        return '第三方服务暂时不可用，请稍后再试。';
      default:
        return fallbackMessage;
    }
  }

  static AppError _fromDioException(
    DioException error, {
    required String area,
    StackTrace? stackTrace,
    required String fallbackTitle,
    required String fallbackMessage,
  }) {
    final apiError = _apiEnvelopeFromResponseData(error.response?.data);
    if (apiError != null) {
      return AppError(
        code: apiError.errcode.toString(),
        title: fallbackTitle,
        message: _messageForApiError(apiError, fallbackMessage),
        rawError: error,
        stackTrace: stackTrace,
      );
    }

    final statusCode = error.response?.statusCode;
    final code = statusCode == null
        ? '$area-NETWORK'
        : '$area-HTTP-$statusCode';

    if (statusCode == 401) {
      return AppError(
        code: code,
        title: '登录状态异常',
        message: '登录状态可能已失效，请退出后重新登录。',
        rawError: error,
        stackTrace: stackTrace,
      );
    }

    if (statusCode == 403) {
      return AppError(
        code: code,
        title: '没有访问权限',
        message: '当前账号没有权限执行这个操作。',
        rawError: error,
        stackTrace: stackTrace,
      );
    }

    if (statusCode == 404) {
      return AppError(
        code: code,
        title: '内容不存在',
        message: '请求的内容不存在或已经被删除。',
        rawError: error,
        stackTrace: stackTrace,
      );
    }

    if (statusCode != null && statusCode >= 500) {
      return AppError(
        code: code,
        title: '服务暂时不可用',
        message: '服务器暂时无法完成请求，请稍后再试。',
        rawError: error,
        stackTrace: stackTrace,
      );
    }

    if (error.type == DioExceptionType.connectionTimeout ||
        error.type == DioExceptionType.receiveTimeout ||
        error.type == DioExceptionType.sendTimeout) {
      return AppError(
        code: '$area-TIMEOUT',
        title: '请求超时',
        message: '网络响应时间过长，请检查网络后重试。',
        rawError: error,
        stackTrace: stackTrace,
      );
    }

    if (error.type == DioExceptionType.connectionError ||
        error.type == DioExceptionType.unknown) {
      return AppError(
        code: '$area-NETWORK',
        title: '网络连接失败',
        message: '无法连接到服务，请检查网络或服务状态。',
        rawError: error,
        stackTrace: stackTrace,
      );
    }

    return AppError(
      code: code,
      title: fallbackTitle,
      message: fallbackMessage,
      rawError: error,
      stackTrace: stackTrace,
    );
  }

  static ApiEnvelopeException? _apiEnvelopeFromResponseData(Object? data) {
    Object? decoded = data;
    if (decoded is String) {
      try {
        decoded = jsonDecode(decoded);
      } on FormatException {
        return null;
      }
    }

    if (decoded is Map) {
      final errcode = decoded['errcode'];
      if (errcode is int && errcode != 0) {
        return ApiEnvelopeException(
          errcode: errcode,
          errmsg: decoded['errmsg'] as String? ?? 'request failed',
          data: decoded['data'],
        );
      }
    }
    return null;
  }
}

void logAppError(AppError error) {
  if (kDebugMode) {
    debugPrint('[${error.code}] ${error.title}: ${error.rawError}');
    final stackTrace = error.stackTrace;
    if (stackTrace != null) {
      debugPrintStack(stackTrace: stackTrace);
    }
  }
}
