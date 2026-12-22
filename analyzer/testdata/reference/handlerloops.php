<?php
namespace Handlerloops;
use function PHPStan\dumpType;
class E { static function cb(): ?callable { return null; } static function n(): ?int { return 1; } 
  static function f(): void {
    $handler = null; $handlers = []; $prev = null; $n = 10;
    while (!\is_array($handler) || !$handler[0] instanceof self) {
      $handler = self::cb();
      if (!$handler) { break; }
      if ($handler !== $prev) { array_unshift($handlers, $handler); $prev = $handler; } elseif (0 === --$n) { $handler = null; break; }
    }
    if (!$handler) { return; }
    dumpType($handlers); dumpType($prev);
  }
  static function g(): void {
    $handler = null; $handlers = []; $prev = null; $n = 10;
    while (!\is_array($handler) || !$handler[0] instanceof self) {
      $handler = self::cb();
      if (!$handler) { break; }
      if ($handler !== $prev) { array_unshift($handlers, $handler); $prev = $handler; } elseif (0 === --$n) { $handler = null; break; }
    }
    foreach ($handlers as $h) { echo 1; }
    dumpType($handlers);
    if (!$handler) { return; }
    dumpType($handlers); dumpType($h);
  }
  static function h(): void {
    $handler = null; $handlers = [];
    while (!\is_array($handler)) {
      $handler = self::cb();
      if (!$handler) { break; }
      $handlers[] = $handler;
    }
    foreach ($handlers as $h) { echo 1; }
    if (!$handler) { return; }
    dumpType($handlers); dumpType($h);
  }
}
