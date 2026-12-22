<?php
namespace Agreed\Rememberedcalls;
class P { public array $m = []; public static ?string $sp = null;
 function g(string $k): ?string { return null; }
 /** @phpstan-impure */ function im(string $k): ?string { return null; }
 function w(string $k): void { $this->m[] = $k; }
 function a(string $k, array $r, self $o): void { if ($o->g($k)) { \Agreed\shown($o->g($k)); $k = 'x'; \Agreed\shown($o->g($k)); } if ($o->im($k)) { \Agreed\shown($o->im($k)); }
  if ($o->g($r['x'])) { \Agreed\shown($o->g($r['x'])); $r['x'] = 1; \Agreed\shown($o->g($r['x'])); }
  if ($this->g($k) !== null) { \Agreed\shown($this->g($k)); $this->w($k); \Agreed\shown($this->g($k)); }
  if ($o->g($k) === 'a') { \Agreed\shown($o->g($k)); foo($o); \Agreed\shown($o->g($k)); $o->m = []; \Agreed\shown($o->g($k)); }
  if ($o->g(strtolower($k)) === 'a') {  }
  if ($o->g(self::$sp ?? 'a') === 'a') { \Agreed\shown($o->g(self::$sp ?? 'a')); }
  if ($r[$r['a']] === 'a') { \Agreed\shown($r[$r['a']]); $r['a'] = 'b'; \Agreed\shown($r[$r['a']]); }
  if (isset($r[$this->m['a']])) {  } if (isset($r[self::$sp])) {  }
  while ($x = $o->g($k)) { $k = $x; } if (!$o->g($k)) { return; } \Agreed\shown($o->g($k)); }
}
function foo(P $p): void {}
