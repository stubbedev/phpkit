<?php
namespace Agreed\Compacted;
class F1 { /** @param array<string, mixed> $u */ function em(string $s, ?string $m, ?array &$u = null, mixed $o = 1): void { $u = []; }
 function g(self $c, $x): void { $c->em('a', null, $used); \Agreed\shown($used); $z = 1 === \count($used ?? []) ? substr(key($used), 1) : null; }
}
/** @method mixed ask(string $q, string $default = null, bool $m = false) */
class F2 { function __call($a, $b) { return 1; } }
class F3 { /** @var string */ public $d = ''; function f(F2 $a): void { $a->ask('a', $this->d ?: null); $a->ask('a', null); } }
class F4 {
 function a(\IteratorAggregate $x, array $loaders): string {
  return match (true) { isset($_ENV['A']) => $_ENV['A'], default => dirname(array_values(array_filter(array_keys(\Composer\Autoload\ClassLoader::getRegisteredLoaders()), fn ($path): bool => ! str_starts_with($path, 'phar://')))[0]) }; }
 /** @param array<string,int> $k */
 function b(array $k): string { \Agreed\shown(array_keys($k)); return dirname(array_values(array_filter(array_keys($k), fn ($path): bool => ! str_starts_with($path, 'phar://')))[0]); }
}
class F5 { protected ?array $matches = null; public ?int $h = 0;
 function m(): array { if (is_array($this->matches)) { return $this->matches; } return $this->matches = ['a' => 'b']; }
 function l(): ?string { return $this->matches[array_keys($this->matches)[$this->h]] ?? null; } }
class F6 { /** @param array<int, mixed> $p */
 public array $p = [];
 function a(array $order, $after = true): void { $index = null; foreach ($order as $e) { if (in_array($e, $this->p)) { $i = array_search($e, $this->p);  if ($after && (is_null($index) || $i >= $index)) { $index = $i + 1; } elseif ($after === false && (is_null($index) || $i < $index)) { $index = $i; } } }
 if (is_null($index) || $index === count($this->p)) { } else {  array_splice($this->p, $index, 0, 1); } } }
class F7 { protected ?string $u = null; protected ?array $vars = null; function isS(): bool { return true; }
 /** @return array */ function g() { if ($this->vars !== null) { return $this->vars; } if ($this->isS()) { return $this->vars; } return []; }
}
final class IT { const J = 2, P = 3, G = 1; const Formats = [self::J => 'jpeg', self::P => 'png', self::G => 'gif'];
 /** @param callable-string $f */ static function inv(string $f): void {}
 /** @param IT::J|IT::P $t */ function a(int $t): void { self::inv('imagecreatefrom' . self::Formats[$t]); self::inv('image' . self::Formats[$t]); \Agreed\shown('image' . self::Formats[$t]); }
 /** @return IT::J|IT::P|IT::G */ function b(string $e): int { $x = array_flip(self::Formats) + ['jpg' => self::J]; $e = strtolower($e); \Agreed\shown($x); if (!isset($x[$e])) { throw new \Exception; } \Agreed\shown($x[$e]); return $x[$e]; }
}
class F8 { /** @return array{a: array, d: array, u: array} */ function s($det) { $c = ['a' => [], 'd' => [], 'u' => []]; if ($det) { $c['d'] = array_values([1]); } $c = array_merge($c, $this->an());  return $c; }
 /** @return array */ function an() { return []; }
}
class F9 { function r(): string { return 'a'; } function x(): object { return new class extends F9 { function r() { return ''; } }; } }
class R1 { /** @return \stdClass */ function rr() { return new \stdClass; } function x(): object { return new class extends R1 { public function rr() { return ''; } }; } }
