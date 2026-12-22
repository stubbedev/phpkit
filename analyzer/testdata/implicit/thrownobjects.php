<?php
namespace Thrownobjects;
class R {} final class F {} interface I {}
function a(object $o): void { throw $o; }
function b(R $o): void { throw $o; }
function c(I $o): void { throw $o; }
function d(F $o): void { throw $o; }
function e(string $o): void { throw new $o(); }
function f(string $o): void { throw $o; }
function g(\Exception|int $o): void { throw $o; }
function h(\Exception|object $o): void { throw $o; }
function i(R|\Exception $o): void { throw $o; }
function j(object|string $o): void { throw $o; }
function k(callable $o): void { throw $o; }
