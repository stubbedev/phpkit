<?php
namespace Handlerbranches;
use function PHPStan\dumpType;
class E { static function cb(): ?callable { return null; } static function n(): ?int { return 1; } 
  static function f(bool $b): void {
    $handler = null; $handlers = [];
    if ($b) { $handler = self::cb(); if (!$handler) { return; } $handlers[] = $handler; }
    dumpType($handler); dumpType($handlers);
    if (is_array($handler)) { dumpType($handlers); }
    if ($handlers === []) { dumpType($handler); }
    if ($handler) { dumpType($handlers); }
  }
  static function g(): void {
    $handler = null; $handlers = []; $prev = null;
    while (!\is_array($handler)) {
      dumpType($handler); dumpType($handlers);
      if ($handler) { dumpType($handlers); }
      $handler = self::cb();
      if (!$handler) { return; }
      if ($handler !== $prev) { $handlers[] = $handler; $prev = $handler; }
    }
    dumpType($handlers);
  }
  static function h(): void {
    $handler = null; $handlers = []; $prev = null;
    while (!\is_array($handler)) {
      $handler = self::cb();
      if (!$handler) { break; }
      if ($handler !== $prev) { $handlers[] = $handler; $prev = $handler; }
    }
    dumpType($handlers);
    if ($handler) { dumpType($handlers); }
  }
}
