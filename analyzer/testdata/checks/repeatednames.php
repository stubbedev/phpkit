<?php
namespace RepeatedNames;
use RepeatedNames\One as Uno;
class One {}
interface Two {}
interface Three {}
function a(iterable|\Traversable $x): void {}
function b(One|Uno $x): void {}
function c(One|\RepeatedNames\One $x): void {}
function d((One&Two)|(Two&Uno) $x): void {}
function e((One&Two&Three)|(Two&Uno) $x): void {}
function f((One&Two)|(One&Two&Three) $x): void {}
function g((One&Two&Three)|(One&Two) $x): void {}
function h(iterable|(\Traversable&Two) $x): void {}
function i(callable|\Closure $x, One|Two $y, iterable|(One&Two) $z, (One&Two)|(One&Three) $w): void {}
class A { public self|A $x; public function f(): static|A { return $this; } public function g(): static|static { return $this; } }
function j(Uno&One $x): void {}
function k(object|(One&Two) $x): void {}
