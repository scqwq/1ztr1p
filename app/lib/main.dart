import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/screens/login_screen.dart';
import 'package:f_1ztrip/screens/conversation_list_screen.dart';
import 'package:f_1ztrip/themes/theme.dart';
import 'package:f_1ztrip/widgets/app_error_view.dart';

void main() {
  runApp(const ProviderScope(child: MyApp()));
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  @override
  Widget build(BuildContext context) {
    final appTheme = MaterialTheme(ThemeData.light().textTheme);
    return MaterialApp(
      title: '简旅',
      theme: appTheme.light(),
      darkTheme: appTheme.dark(),
      home: const AuthGate(),
    );
  }
}

class AuthGate extends ConsumerWidget {
  const AuthGate({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final auth = ref.watch(authStateProvider);

    return auth.when(
      loading: () =>
          const Scaffold(body: Center(child: CircularProgressIndicator())),
      error: (e, stackTrace) {
        final error = AppError.from(
          e,
          area: 'AUTH-GATE',
          stackTrace: stackTrace,
        );
        return Scaffold(body: AppErrorView(error: error));
      },
      data: (isAuthenticated) {
        if (isAuthenticated) {
          return const ConversationListScreen();
        }
        return const LoginScreen();
      },
    );
  }
}
