<?php
namespace Exceptionhandlers;
use function PHPStan\dumpType;
class E { /** @var array<int> */ public array $levels = []; function set(callable $h): void {}
  static function cb(): ?callable { return null; }
  static function f(): void {
    $handler = null; $handlers = []; $prev = null; $n = 10;
    while (!\is_array($handler) || !$handler[0] instanceof self) {
      $handler = self::cb();
      if (!$handler) { break; }
      restore_exception_handler();
      if ($handler !== $prev) { array_unshift($handlers, $handler); $prev = $handler; } elseif (0 === --$n) { $handler = null; break; }
    }
    dumpType($handlers); dumpType($handler);
    foreach ($handlers as $h) { set_exception_handler($h); }
    if (!$handler) { return; }
    dumpType($handler); dumpType($handler[0]);
    if ($handler !== $h) { $handler[0]->set($h); }
    dumpType($handler); dumpType($handler[0]);
    $handler = $handler[0];
    dumpType($handler);
    echo $handler->levels[1];
  }
  static function g(?callable $c): void {
    while (!\is_array($c) || !$c[0] instanceof self) { $c = self::cb(); if (!$c) { break; } }
    dumpType($c);
    if (!$c) { return; }
    dumpType($c); dumpType($c[0]);
  }
  static function h(?callable $c): void {
    if (!\is_array($c) || !$c[0] instanceof self) { $c = null; }
    dumpType($c);
    if (!$c) { return; }
    dumpType($c); dumpType($c[0]);
  }
  /** @param array<int> $l */
  static function i(array $l, bool $b): void {
    $x = null; $hs = [];
    while (!$x) { $x = self::cb(); if ($b) { $hs[] = 1; } else { break; } }
    foreach ($hs as $h) { echo 1; }
    echo $h;
    if ($l) { $x = 1; } else { $x = 0; }
    foreach ($l as $k) { echo 1; }
    if ($x) { echo $k; }
    if (!$l) { return; }
    foreach ($l as $kk) { echo 1; }
    echo $kk;
  }
  static function j(): void {
    $handler = null; $hs = [];
    while ($handler === null) { $handler = self::cb(); if (!$handler) { break; } $hs[] = $handler; }
    foreach ($hs as $h) { echo 1; }
    if (!$handler) { return; }
    echo $h;
  }
}
