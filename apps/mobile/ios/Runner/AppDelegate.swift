import Flutter
import UIKit
import DeviceCheck

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    let channel = FlutterMethodChannel(
      name: "io.fenlow/integrity",
      binaryMessenger: engineBridge.applicationRegistrar.messenger()
    )
    channel.setMethodCallHandler { call, result in
      let service = DCAppAttestService.shared
      guard service.isSupported else {
        result(FlutterError(code: "integrity_unavailable", message: "App Attest is unavailable", details: nil))
        return
      }
      if call.method == "ios_key" {
        service.generateKey { key, error in
          DispatchQueue.main.async {
            if let key = key, error == nil {
              result(key)
            } else {
              result(FlutterError(code: "integrity_unavailable", message: "Key creation failed", details: nil))
            }
          }
        }
        return
      }
      guard let args = call.arguments as? [String: String],
            let key = args["key"],
            let encoded = args["hash"],
            let hash = Data(base64Encoded: encoded), hash.count == 32 else {
        result(FlutterError(code: "invalid_input", message: "Invalid attestation input", details: nil))
        return
      }
      let complete: (Data?, Error?) -> Void = { data, error in
        DispatchQueue.main.async {
          if let data = data, error == nil {
            result(data.base64EncodedString())
          } else {
            result(FlutterError(code: "integrity_unavailable", message: "App Attest failed", details: nil))
          }
        }
      }
      switch call.method {
      case "ios_attest":
        service.attestKey(key, clientDataHash: hash, completionHandler: complete)
      case "ios_assert":
        service.generateAssertion(key, clientDataHash: hash, completionHandler: complete)
      default:
        result(FlutterMethodNotImplemented)
      }
    }
  }
}
