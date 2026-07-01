import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

Future<T?> pushAppRoute<T>(
  BuildContext context,
  String location, {
  Object? extra,
  WidgetBuilder? fallbackBuilder,
}) {
  try {
    return context.push<T>(location, extra: extra);
  } on Object catch (error) {
    if (error is! AssertionError && error is! StateError) rethrow;
    final builder = fallbackBuilder;
    if (builder == null) rethrow;
    return Navigator.push<T>(context, MaterialPageRoute<T>(builder: builder));
  }
}

void goAppRoute(
  BuildContext context,
  String location, {
  WidgetBuilder? fallbackBuilder,
}) {
  try {
    context.go(location);
  } on Object catch (error) {
    if (error is! AssertionError && error is! StateError) rethrow;
    final builder = fallbackBuilder;
    if (builder == null) rethrow;
    Navigator.pushAndRemoveUntil<void>(
      context,
      MaterialPageRoute<void>(builder: builder),
      (_) => false,
    );
  }
}
