

import 'dart:ui';

import 'package:proj4dart/proj4dart.dart' as proj4;

proj4.Projection epsg4326 = proj4.Projection.get('EPSG:4326')!;
proj4.Projection epsg3812 =
    proj4.Projection.get('EPSG:3812') ??
    proj4.Projection.add(
      'EPSG:3812',
      '+proj=lcc +lat_0=50.797815 +lon_0=4.35921583333333 +lat_1=49.8333333333333 +lat_2=51.1666666666667 +x_0=649328 +y_0=665262 +ellps=GRS80 +units=m +no_defs +type=crs',
    );

proj4.Point epsg4326ToEpsg3812(proj4.Point spPoint) {
  return epsg4326.transform(epsg3812, spPoint);
}

final epsg3812Bounds = Rect.fromPoints(
    Offset(542250, 521160), // lower left
    Offset(795190, 667720), // upper right
  );

String addCrsToRequest(String request) {
  return "$request/epsg/3812";
}