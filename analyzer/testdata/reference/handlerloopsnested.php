<?php
namespace Handlerloopsnested;
use function PHPStan\dumpType;
class E { static function cb(): ?callable { return null; } static function n(): ?int { return 1; } 
  static function f(): void {
    $handler = null; $handlers = []; $prev = null; $n = 10;
    while (!\is_array($handler)) {
      $handler = self::cb();
      if (!$handler) { break; }
      if ($handler !== $prev) { $handlers[] = $handler; $prev = $handler; } else { dumpType($prev); dumpType($handlers); }
      dumpType($handlers);
    }
    if ($handlers === []) { dumpType($handler); }
    if ($handler) { dumpType($handlers); }
  }
  static function g(): void {
    $handler = null; $handlers = []; $prev = null; $n = 10;
    while (!\is_array($handler)) {
      $handler = self::cb();
      if (!$handler) { break; }
      $handlers[] = $handler;
    }
    if ($handlers === []) { dumpType($handler); }
    if ($handler) { dumpType($handlers); }
  }
  static function h(): void {
    $handler = null; $handlers = []; $prev = null; $n = 10;
    while (!\is_array($handler)) {
      $handler = self::cb();
      if (!$handler) { break; }
      if ($handler !== $prev) { $handlers[] = $handler; $prev = $handler; } elseif (0 === --$n) { $handler = null; break; } 
    }
    if ($handlers === []) { dumpType($handler); }
    if ($handler) { dumpType($handlers); }
  }
}
