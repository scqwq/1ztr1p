class ApiEnvelopeException implements Exception {
  final int errcode;
  final String errmsg;
  final Object? data;

  const ApiEnvelopeException({
    required this.errcode,
    required this.errmsg,
    this.data,
  });

  @override
  String toString() => 'ApiEnvelopeException($errcode, $errmsg)';
}

class ChatStreamProtocolException implements Exception {
  final String message;

  const ChatStreamProtocolException(this.message);

  @override
  String toString() => message;
}
