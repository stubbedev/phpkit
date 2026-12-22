<?php
namespace Undefinedbyvalue;
function a(bool $b): void {
  if ($b) { $l = 1; }
  $f = function () use ($l) { return $l; };
  $g = function () use (&$l) { return $l; };
  $h = function () use ($n) { return $n; };
}
function b(bool $b): void {
  if ($b) { $l = 1; }
  $h = fn () => $l;
}
