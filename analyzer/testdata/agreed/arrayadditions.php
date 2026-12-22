<?php
namespace Agreed\Arrayadditions;
class Sup { public ?\Closure $h = null; private bool $fl = false;
 /** @param array<string> $file */
 function f(array $file, string $o, $m): void {
  $orig = null;
  if ($o === 'a') { $orig = $m; $m = 'x'; }
  \Agreed\shown($orig);
 }
 /** @var array<string, list<array{string, mixed}>> */ public array $qs = [];
 /** @var list<array{0: string, 1: mixed}> */ public array $q = [];
 function ask(string $t): void { foreach ($this->q as $i => [$e, $a]) { if ($t != $e) { continue; } if ($i !== array_key_first($this->q)) { \Agreed\shown(reset($this->q)); echo reset($this->q)[0]; } \Agreed\shown($this->q); } }
 /** @param list<int> $l */
 function r(array $l): void { foreach ($l as $x) { \Agreed\shown(reset($l)); \Agreed\shown(end($l)); \Agreed\shown(current($l)); } if ($l) { \Agreed\shown(reset($l)); } }
 /** @param mixed $p
  * @return array{verify?: bool|string} */
 static function norm($p): array { if (!\is_array($p)) { throw new \Exception; } foreach ($p as $k => $v) { if ($k !== 'verify') { throw new \Exception; } if (!is_bool($v) && !is_string($v)) { throw new \Exception; } } \Agreed\shown($p); return $p; }
 function lint(array $d, array $er): void { \Agreed\shown(array_map(static fn (string $l, array $m) => [implode(', ', array_map(self::esc(...), $m)), !\array_key_exists($l, $er)], array_keys($d), $d)); }
 static function esc(string $s): string { return $s; }
 /** @param array<string, \stdClass> $rs */
 function html(array $rs, ?string $h): void { $c = []; $h = $this->g(); foreach ($rs as $n => $p) { if ($n === 'x') { continue; } foreach ([1, 2] as $_) { if (!str_contains($h ?? '', $n)) { continue; } $c['cid:' . $n] = 'cid:'; continue 2; } } \Agreed\shown($h); if ($c) { \Agreed\shown($h); echo strtr($h, $c); } }
 function g(): ?string { return null; }
}
