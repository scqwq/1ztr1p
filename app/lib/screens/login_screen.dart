import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:f_1ztrip/widgets/app_toast.dart';
import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:gap/gap.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';

class LoginScreen extends ConsumerStatefulWidget {
  const LoginScreen({super.key});

  @override
  ConsumerState<LoginScreen> createState() => _LoginScreenState();
}

enum _AuthMode { login, register, invite }

class _LoginScreenState extends ConsumerState<LoginScreen> {
  final _usernameController = TextEditingController();
  final _passwordController = TextEditingController();
  final _confirmPasswordController = TextEditingController();
  final _inviteController = TextEditingController();
  _AuthMode _mode = _AuthMode.login;
  bool _publicRegistration = false;
  bool _loading = false;

  bool get _isLogin => _mode == _AuthMode.login;
  bool get _isInvite => _mode == _AuthMode.invite;

  @override
  void initState() {
    super.initState();
    _loadRegistrationSettings();
  }

  Future<void> _loadRegistrationSettings() async {
    try {
      final enabled = await ref
          .read(apiServiceProvider)
          .publicRegistrationEnabled();
      if (mounted) setState(() => _publicRegistration = enabled);
    } catch (_) {
      // Keep login and invite registration available if the lookup fails.
    }
  }

  void _selectMode(_AuthMode mode) {
    setState(() {
      _mode = mode;
      if (!_isInvite) _inviteController.clear();
      if (_isLogin) _confirmPasswordController.clear();
    });
  }

  @override
  void dispose() {
    _usernameController.dispose();
    _passwordController.dispose();
    _confirmPasswordController.dispose();
    _inviteController.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_loading) return;
    final username = _usernameController.text.trim();
    final password = _passwordController.text;
    final confirmPassword = _confirmPasswordController.text;
    final inviteCode = _inviteController.text.trim();
    if (username.isEmpty || password.isEmpty) {
      showErrorMessageToast(context, '请输入用户名和密码');
      return;
    }
    if (_isInvite && inviteCode.isEmpty) {
      showErrorMessageToast(context, '请输入邀请码');
      return;
    }
    if (!_isLogin && confirmPassword != password) {
      showErrorMessageToast(context, '两次输入的密码不一致');
      return;
    }

    setState(() => _loading = true);

    try {
      final auth = ref.read(authStateProvider.notifier);
      if (_isLogin) {
        await auth.login(username, password);
      } else {
        await auth.register(
          username,
          password,
          confirmPassword: confirmPassword,
          inviteCode: _isInvite ? inviteCode : null,
        );
      }
    } catch (e, stackTrace) {
      final response = e is DioException ? e.response : null;
      final data = response?.data;
      if (!_isLogin &&
          (response?.statusCode == 400 || response?.statusCode == 403) &&
          data is Map &&
          data['errmsg'] is String) {
        if (mounted) showErrorMessageToast(context, data['errmsg'] as String);
        return;
      }
      final error = AppError.from(
        e,
        area: _isLogin ? 'AUTH-LOGIN' : 'AUTH-REGISTER',
        stackTrace: stackTrace,
        fallbackTitle: _isLogin ? '登录失败' : '注册失败',
        fallbackMessage: _isLogin ? '登录没有成功，请检查账号信息后重试。' : '注册没有成功，请稍后重试。',
      );
      logAppError(error, module: 'Auth');
      if (mounted) {
        showErrorToast(context, error);
      }
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Scaffold(
      body: SafeArea(
        child: LayoutBuilder(
          builder: (context, constraints) {
            final maxWidth = constraints.maxWidth > 520
                ? 440.0
                : double.infinity;
            return Center(
              child: SingleChildScrollView(
                padding: const EdgeInsets.all(24),
                child: ConstrainedBox(
                  constraints: BoxConstraints(maxWidth: maxWidth),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      const SizedBox(
                        height: 214,
                        child: TravelPhotoCard(
                          photo: TravelPhotos.westLake,
                          title: '简旅',
                          subtitle: '把灵感、攻略和订单整理成一条可出发的路线',
                          tag: 'AI 旅行助理',
                        ),
                      ),
                      const Gap(18),
                      const ZTripBrandMark(size: 52),
                      const Gap(20),
                      Text(
                        '少一点切换，多一点出发的确定感',
                        style: Theme.of(context).textTheme.headlineMedium
                            ?.copyWith(fontWeight: FontWeight.w900),
                      ),
                      const Gap(8),
                      Text(
                        '登录后继续你的旅行会话，让 Agent 帮你把车票、天气、酒店和行程接起来。',
                        style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                          color: colorScheme.onSurfaceVariant,
                          height: 1.5,
                        ),
                      ),
                      const Gap(28),
                      Card(
                        child: Padding(
                          padding: const EdgeInsets.all(20),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                _isLogin
                                    ? '欢迎回来'
                                    : _isInvite
                                    ? '邀请码注册'
                                    : '创建账号',
                                style: Theme.of(context).textTheme.titleLarge
                                    ?.copyWith(fontWeight: FontWeight.w800),
                              ),
                              const Gap(18),
                              TextField(
                                controller: _usernameController,
                                decoration: const InputDecoration(
                                  labelText: '用户名',
                                  prefixIcon: Icon(Icons.person_rounded),
                                ),
                                textInputAction: TextInputAction.next,
                              ),
                              if (_isInvite) ...[
                                const Gap(14),
                                TextField(
                                  controller: _inviteController,
                                  decoration: const InputDecoration(
                                    labelText: '邀请码',
                                  ),
                                  autocorrect: false,
                                  enableSuggestions: false,
                                  textInputAction: TextInputAction.next,
                                ),
                              ],
                              const Gap(14),
                              TextField(
                                controller: _passwordController,
                                decoration: const InputDecoration(
                                  labelText: '密码',
                                  prefixIcon: Icon(Icons.lock_rounded),
                                ),
                                obscureText: true,
                                textInputAction: _isLogin
                                    ? TextInputAction.done
                                    : TextInputAction.next,
                                onSubmitted: _isLogin ? (_) => _submit() : null,
                              ),
                              if (!_isLogin) ...[
                                const Gap(14),
                                TextField(
                                  controller: _confirmPasswordController,
                                  decoration: const InputDecoration(
                                    labelText: '确认密码',
                                  ),
                                  obscureText: true,
                                  textInputAction: TextInputAction.done,
                                  onSubmitted: (_) => _submit(),
                                ),
                              ],
                              const Gap(20),
                              SizedBox(
                                width: double.infinity,
                                child: FilledButton(
                                  key: const Key('auth_submit_button'),
                                  onPressed: _loading ? null : _submit,
                                  child: _loading
                                      ? const SizedBox(
                                          height: 20,
                                          width: 20,
                                          child: CircularProgressIndicator(
                                            strokeWidth: 2,
                                          ),
                                        )
                                      : Text(_isLogin ? '登录' : '注册并开始'),
                                ),
                              ),
                              const Gap(8),
                              Center(
                                child: Wrap(
                                  alignment: WrapAlignment.center,
                                  children: [
                                    if (_isLogin) ...[
                                      if (_publicRegistration)
                                        TextButton(
                                          onPressed: _loading
                                              ? null
                                              : () =>
                                                  _selectMode(_AuthMode.register),
                                          child: const Text('创建新账号'),
                                        ),
                                      TextButton(
                                        onPressed: _loading
                                            ? null
                                            : () => _selectMode(_AuthMode.invite),
                                        child: const Text('邀请码注册'),
                                      ),
                                    ] else
                                      TextButton(
                                        onPressed: _loading
                                            ? null
                                            : () => _selectMode(_AuthMode.login),
                                        child: const Text('已有账号，去登录'),
                                      ),
                                  ],
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            );
          },
        ),
      ),
    );
  }
}
