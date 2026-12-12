import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:package_info_plus/package_info_plus.dart';
import 'package:dnd/features/shared/app_version_label.dart';

void main() {
  testWidgets('AppVersionLabel shows the installed version', (tester) async {
    PackageInfo.setMockInitialValues(
      appName: 'Villum',
      packageName: 'xyz.vandijke.villum',
      version: '3.7.4',
      buildNumber: '592',
      buildSignature: '',
    );

    await tester.pumpWidget(
      const MaterialApp(home: Scaffold(body: AppVersionLabel())),
    );
    await tester.pumpAndSettle();

    expect(find.text('Version 3.7.4 (592)'), findsOneWidget);
  });
}
