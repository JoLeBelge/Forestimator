import 'package:fforestimator/globals.dart' as gl;

import 'dart:convert';
import 'dart:core';

import 'package:crypto/crypto.dart';
import 'package:http/http.dart' as http;

//import 'package:firebase_auth/firebase_auth.dart';
//import 'package:flutter_facebook_auth/flutter_facebook_auth.dart';

class Login {
  String? _token;
  String? get token => _token;
  String name = "";
  String forename = "";
  String mail = "";
  String password = "";

  Login() {
    deserialize();
  }

  void setToken(String token) async {
    _token = token;
  }

  void clearToken() {
    _token = null;
  }

  bool isLoggedIn() {
    return _token != null;
  }

  Future<String> auth(String mail, String method, {String? password, String? name, String? forename}) async {
    switch (method) {
      case "login":
        return await requestTokenFromServer(mail, password!) ? "ok" : "nok";
      case "register":
        return await registerOnServer(mail, password!, name!, forename!) ? "ok" : "nok";
      case "reset":
        return await resetPassword(mail) ? "ok" : "nok";
      case "logout":
      default:
        return await logout() ? "ok" : "nok";
      //case "facebook": await signInWithFacebook();
    }
  }

  Future<bool> requestTokenFromServer(String mail, String password) async {
    String hashedPassword = sha256.convert(utf8.encode(password)).toString();
    http.Response response = await http.post(
      Uri.parse('https://forestimator.gembloux.ulg.ac.be/dev/login'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({'username': mail, 'password_hash': hashedPassword}), // Set body here
    );
    if (response.statusCode != 200 || response.body.split('token').length < 2) {
      setToken('not registered on server');
      return false;
    }
    setToken(response.body.split('token')[1].split(':"')[1].trim().split('"}')[0]);
    return true;
  }

  Future<bool> registerOnServer(String mail, String password, String name, String forename) async {
    String hashedPassword = sha256.convert(utf8.encode(password)).toString();
    http.Response response = await http.post(
      Uri.parse('https://forestimator.gembloux.ulg.ac.be/dev/register'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({'usermail': mail, 'username': name, 'userforename': forename, 'password_hash': hashedPassword}),
    );
    if (!(response.statusCode != 200 && response.bodyBytes[0] == 79 && response.bodyBytes[1] == 75)) {
      gl.print("server said not OK to geometry");
      return false;
    }
    return true;
  }

  Future<bool> resetPassword(String mail) async {
    http.Response res = await http.post(
      Uri.parse('https://forestimator.gembloux.ulg.ac.be/dev/reset'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({'username': mail}), // Set body here
    );
    return true;
  }

  Future<bool> logout() async {
    clearToken();
    return true;
  }

  void serialize() async {
    await gl.shared!.setStringList('UserDATA', <String>[name, forename, mail, password]);
  }

  void deserialize() {
    List<String> data = gl.shared!.getStringList('UserDATA') ?? ["", "", "", ""];
    if (data.length < 4) {
      data.add("");
    }
    name = data[0];
    forename = data[1];
    mail = data[2];
    password = data[3];
  }

  bool validUserData() {
    return forename.isNotEmpty && mail.isNotEmpty && name.isNotEmpty && validMail(mail) && validPassword(password);
  }

  static bool validMail(String str) {
    List<String> first = str.split("@");
    if (first.length != 2) return false;
    if (!first[1].contains(".")) return false;
    List<String> second = first[1].split(".");
    if (second.length != 2) return false;
    if (second[1].isEmpty) return false;

    for (int i = 0; i < first[0].length; i++) {
      if (!_containsAllowedCharacters(first[0][i], ".!#\$&%'*+-/=?^_`{}|~") &&
          !first[0][i].contains(RegExp(r'[A-Z]')) &&
          !first[0][i].contains(RegExp(r'[a-z]')) &&
          !first[0][i].contains(RegExp(r'[0-9]'))) {
        return false;
      }
    }
    for (int i = 0; i < first[1].length; i++) {
      if (!_containsAllowedCharacters(first[1][i], ".-") &&
          !first[1][i].contains(RegExp(r'[A-Z]')) &&
          !first[1][i].contains(RegExp(r'[a-z]')) &&
          !first[1][i].contains(RegExp(r'[0-9]'))) {
        return false;
      }
    }
    return true;
  }

  static bool validPassword(String pw) {
    return (pw.isNotEmpty && pw.length > 5 && pw.length < 10);
  }

  static bool _containsAllowedCharacters(String that, String allowed) {
    String allowedCharacters = ".!#\$&%'*+-/=?^_`{}|~";
    for (int j = 0; j < allowedCharacters.length; j++) {
      if (that.contains(allowedCharacters[j])) {
        return true;
      }
    }
    return false;
  }

  /*  final FirebaseAuth _auth = FirebaseAuth.instance;
  final String backendUrl = "https://forestimator.gembloux.ulg.ac.be/auth/${gl.login.method}";

  Future<void> signInWithFacebook() async {
    try {
      // 1. Trigger Facebook Login to get the Access Token
      final LoginResult result = await FacebookAuth.instance.login();

      if (result.status == LoginStatus.success) {
        // 2. Create a Firebase Credential using the Facebook Access Token
        final OAuthCredential credential = FacebookAuthProvider.credential(result.accessToken!.token);

        // 3. Sign in to Firebase with the credential
        final UserCredential userCredential = await _auth.signInWithCredential(credential);
        final User? user = userCredential.user;

        if (user != null) {
          // 4. Get the ID Token (JWT) from Firebase
          final String? idToken = await user.getIdToken();

          if (idToken != null) {
            // 5. Send the token to your Go backend
            //await verifyTokenOnBackend(idToken);
          }
        }
      } else {
        gl.print("Facebook Login Failed: ${result.message}");
      }
    } catch (e) {
      gl.print("Error during Facebook Auth: $e");
    }
  }*/
}
