<?php
namespace Agreed\GuardedStatics;
class M { public function add(int $i): static { return $this; } }
class O { public function other(): void {} }
/** @param class-string<\DateTimeZone> $n
 * @param class-string $any */
function s(string $n, string $any): mixed {
  if (method_exists($n, 'instance')) { $n::instance(); }
  if (method_exists($any, 'instance')) { $any::instance(); }
  if (!method_exists($n, 'instance')) { $n::other(); return 1; }
  $n::INSTANCE();
  return $n::instance();
}
/** @param class-string<\DateTimeZone> $n
 * @param class-string<\DateTimeZone> $m */
function t(string $n, string $m): void {
  if (method_exists($n, 'instance')) { $n = $m; $n::instance(); }
  $m::instance();
}
/** @param class-string<\DateTimeZone>|class-string<O> $n */
function b(string $n): mixed { return method_exists($n, 'instance') ? $n::instance() : 1; }
