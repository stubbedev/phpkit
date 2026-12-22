<?php
namespace Agreed\Loopedshapes;
/** @param list<array{string, \stdClass}> $ds
 * @return list<array{string, \stdClass}> */
function b1(array $ds): array { $a = []; foreach ($ds as $e) { $a[] = $e; } \Agreed\shown($a); return $a; }
/** @param list<array{string, \stdClass}> $ds
 * @return list<array{string, \stdClass}> */
function b2(array $ds): array { $s = $d = []; foreach ($ds as $e) { $d[] = $e; do { $c = count($s); foreach ($d as $k => [$id]) { if ($id === 'x') { continue; } $s[] = $d[$k]; unset($d[$k]); } } while ($d && $c < count($s)); } \Agreed\shown([$s, $d]); return array_merge($s, $d); }
/** @return array<int, array{0: string, 1: string}> */
function b3(string $src): array { $out = []; $cur = null; $new = 'k'; $b = ''; foreach (token_get_all($src) as $t) { if (is_array($t)) { $new = 'z'; } else { $new = $t === '"' ? 's' : 'k'; } if ($cur === null) { $cur = $new; } if ($cur !== $new) { $out[] = [$cur, $b]; $b = ''; $cur = $new; } $b .= is_array($t) ? $t[1] : $t; } $out[] = [$new, $b]; \Agreed\shown($out); return $out; }
/** @param array<array{string,string}> $ts
 * @return array<int, array<int, array{0: string, 1: non-empty-string}>> */
function b4(array $ts, int $st): array { $ls = []; $l = []; foreach ($ts as $t) { foreach (explode("\n", $t[1]) as $c => $tl) { if ($c > 0) { $ls[$st++] = $l; $l = []; } if ($tl === '') { continue; } $l[] = [$t[0], $tl]; } } $ls[$st++] = $l; \Agreed\shown($ls); return $ls; }
class C { protected ?array $n = null; public ?string $q = null; const F = [1 => 'a', 2 => 'b'];
 function g1(): array { $this->n ??= self::all()['x'] ?? ['a' => 1]; \Agreed\shown($this->n); return $this->n; }
 function g2(): string { $this->q ??= $this->s(); return $this->q; }
 /** @return 'a'|'b' */ function s(): string { return 'a'; }
 static function all(): array { return []; }
 /** @return 1|2|3 */ function g3(string $x): int { $e = array_flip(self::F) + ['c' => 3];  $x = strtolower($x); if (!isset($e[$x])) { throw new \Exception; }  return $e[$x]; }
 function sh(): array { if ($this->n !== null) { return $this->n; } if ($this->isS()) { \Agreed\shown($this->n); return $this->n; } return []; }
 function isS(): bool { return true; }
 function v(): void {} function w(): ?int { return $this->v(); }
}
/** @return array{verify?: bool|string} */
function pt(mixed $p): array { if (!is_array($p)) { throw new \Exception; } foreach ($p as $k => $v) { if ($k !== 'verify') { throw new \Exception; } if (!is_bool($v) && !is_string($v)) { throw new \Exception; } } \Agreed\shown($p); return $p; }
function cp(string $v): void { $g = []; $pa = []; foreach (explode(',', $v) as $x) { if (!preg_match('/^(?<domain>\d+)-(?<sequence>\d+)$/', $x, $m)) { continue; } $domain = $m['domain']; $sequence = new \stdClass; if (!isset($pa[$domain]) || $sequence == $pa[$domain]['sequence']) { $g[$domain] = $x; $pa[$domain] = compact('domain', 'sequence'); } } ksort($g);  ksort($pa);  }

function an(): array { return []; }
/** @return array{a: string, b: string, c: string} */ function mp(): array { $c = array_map(static fn (string|int|null $v): string => (string) $v, ur()); \Agreed\shown($c); $c['c'] = $c['a']; return $c; }
/** @return array{a: ?string, b: ?int} */ function ur(): array { return ['a' => null, 'b' => 1]; }
/** @param array<array{0:string, 1:?string}> $p
 * @return array<int, array{0:string, 1:string|null}> */ function rd(array $p): array { $d = static function (array $x): array { [$k, $v] = $x; return [(string) $k, $v === null ? null : 'a']; }; return array_reduce($p, fn (array $c, array $x) => [...$c, $d($x)], []); }
/** @return non-empty-string */ function od(string $b): string { \Agreed\shown([$b[6] . $b[7], $b[1]]); return $b[6] . $b[7] . substr($b, 8); }
function nn(): void { $x = null; try { $x = new \stdClass; } catch (\Throwable $e) { $x = null; } $x ?: throw new \Exception; \Agreed\shown($x); }
