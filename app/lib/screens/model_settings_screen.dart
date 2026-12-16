import 'package:dio/dio.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/services/api_error.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class ModelSettingsScreen extends ConsumerStatefulWidget {
  const ModelSettingsScreen({super.key});

  @override
  ConsumerState<ModelSettingsScreen> createState() =>
      _ModelSettingsScreenState();
}

class _ModelSettingsScreenState extends ConsumerState<ModelSettingsScreen> {
  final _form = GlobalKey<FormState>();
  final _model = TextEditingController();
  final _base = TextEditingController();
  final _key = TextEditingController();
  bool _busy = false;
  bool _hasKey = false;
  String _savedURL = '';
  String _status = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _model.dispose();
    _base.dispose();
    _key.dispose();
    super.dispose();
  }

  Future<void> _perform(Future<void> Function() action) async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _status = '';
    });
    try {
      await action();
    } on DioException catch (error) {
      final body = error.response?.data;
      if (mounted) {
        setState(() {
          _status = body is Map && body['errmsg'] is String
              ? body['errmsg'] as String
              : '连接失败，请稍后重试。';
        });
      }
    } on ApiEnvelopeException catch (error) {
      if (mounted) setState(() => _status = error.errmsg);
    } catch (_) {
      if (mounted) setState(() => _status = '操作失败，请稍后重试。');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  void _apply(Map<String, dynamic> data) {
    _model.text = data['model'] as String? ?? '';
    _savedURL = data['base_url'] as String? ?? '';
    _base.text = _savedURL;
    _key.clear();
    _hasKey = data['has_api_key'] == true;
  }

  Future<void> _load() => _perform(() async {
    final data = await ref.read(apiServiceProvider).getModelSettings();
    if (mounted) setState(() => _apply(data));
  });

  Future<void> _save() async {
    if (!(_form.currentState?.validate() ?? false)) return;
    await _perform(() async {
      final data = await ref.read(apiServiceProvider).saveModelSettings(
        model: _model.text.trim(),
        baseURL: _base.text.trim(),
        apiKey: _key.text,
      );
      if (!mounted) return;
      setState(() {
        _apply(data);
        _status = '模型配置已保存。';
      });
    });
  }

  Future<void> _test() => _perform(() async {
    await ref.read(apiServiceProvider).testModelSettings();
    if (mounted) setState(() => _status = '连接成功。');
  });

  Future<void> _delete() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('清除模型配置？'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('取消'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('清除'),
          ),
        ],
      ),
    );
    if (!mounted || confirmed != true) return;
    await _perform(() async {
      await ref.read(apiServiceProvider).deleteModelSettings();
      if (!mounted) return;
      setState(() {
        _apply({});
        _status = '模型配置已清除。';
      });
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('模型配置')),
      body: SafeArea(
        child: Form(
          key: _form,
          child: ListView(
            padding: const EdgeInsets.all(24),
            children: [
              TextFormField(
                controller: _model,
                enabled: !_busy,
                decoration: const InputDecoration(labelText: '模型名称'),
                validator: (value) =>
                    value == null || value.trim().isEmpty ? '请输入模型名称' : null,
              ),
              const SizedBox(height: 16),
              TextFormField(
                controller: _base,
                enabled: !_busy,
                keyboardType: TextInputType.url,
                autocorrect: false,
                decoration: const InputDecoration(
                  labelText: 'Base URL',
                  hintText: 'https://api.example.com/v1',
                ),
                validator: (value) {
                  final url = Uri.tryParse(value?.trim() ?? '');
                  return url != null && url.scheme == 'https' && url.host.isNotEmpty
                      ? null
                      : '请输入公网 HTTPS 地址';
                },
              ),
              const SizedBox(height: 16),
              TextFormField(
                controller: _key,
                enabled: !_busy,
                obscureText: true,
                enableSuggestions: false,
                autocorrect: false,
                decoration: InputDecoration(
                  labelText: 'API Key',
                  hintText: _hasKey ? '已保存，留空可保留' : null,
                ),
                validator: (value) {
                  if ((!_hasKey || _base.text.trim() != _savedURL) &&
                      (value?.trim().isEmpty ?? true)) {
                    return '请输入 API Key';
                  }
                  return null;
                },
              ),
              const SizedBox(height: 16),
              const Text('聊天与工具结果会发送到你配置的模型服务。'),
              const SizedBox(height: 16),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  FilledButton(
                    onPressed: _busy ? null : _save,
                    child: const Text('保存模型'),
                  ),
                  OutlinedButton(
                    onPressed: _busy || !_hasKey ? null : _test,
                    child: const Text('测试已保存配置'),
                  ),
                  TextButton(
                    onPressed: _busy || !_hasKey ? null : _delete,
                    child: const Text('清除配置'),
                  ),
                ],
              ),
              if (_busy) const LinearProgressIndicator(),
              if (_status.isNotEmpty)
                Semantics(
                  liveRegion: true,
                  child: Padding(
                    padding: const EdgeInsets.only(top: 12),
                    child: Text(_status),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
