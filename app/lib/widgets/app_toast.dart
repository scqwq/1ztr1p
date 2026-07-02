import 'package:flutter/material.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:toastification/toastification.dart';

void showErrorToast(BuildContext context, AppError error) {
  _showToast(
    context,
    type: ToastificationType.error,
    title: error.title,
    message: error.userMessage,
  );
}

void showErrorMessageToast(
  BuildContext context,
  String message, {
  String title = '操作失败',
}) {
  _showToast(
    context,
    type: ToastificationType.error,
    title: title,
    message: message,
  );
}

void showSuccessToast(BuildContext context, String message) {
  _showToast(
    context,
    type: ToastificationType.success,
    title: '已完成',
    message: message,
  );
}

void _showToast(
  BuildContext context, {
  required ToastificationType type,
  required String title,
  required String message,
}) {
  toastification.show(
    context: context,
    type: type,
    style: ToastificationStyle.flatColored,
    alignment: Alignment.topCenter,
    title: Text(title),
    description: Text(message),
    animationDuration: const Duration(milliseconds: 180),
    autoCloseDuration: const Duration(seconds: 3),
    showProgressBar: false,
    closeOnClick: true,
    dragToClose: true,
    sizeConstraints: const BoxConstraints(maxWidth: 560),
  );
}
