<?php
namespace Agreed\Textconversions { class Scalar {} class Boolean {} class Double {} class Number {} class Numeric {} class Integer {} class Resource {} class Mixed_ {} class Nothing {} class Void_ {} class Real {} class Callback {} }
namespace Agreed\Textconversions {
use Agreed\Textconversions\Scalar; use Agreed\Textconversions\Boolean; use Agreed\Textconversions\Double; use Agreed\Textconversions\Number; use Agreed\Textconversions\Numeric; use Agreed\Textconversions\Integer; use Agreed\Textconversions\Resource; use Agreed\Textconversions\Nothing; use Agreed\Textconversions\Callback;
/** @param list<Scalar> $a
 * @param list<Boolean> $b
 * @param list<Double> $c
 * @param list<Number> $d
 * @param list<Numeric> $e
 * @param list<Integer> $f
 * @param list<Resource> $g
 * @param list<scalar> $h
 * @param list<integer> $i
 * @param list<never> $j
 * @param list<Nothing> $k
 * @param list<Callback> $l */
function kw(array $a, array $b, array $c, array $d, array $e, array $f, array $g, array $h, array $i, array $j, array $k, array $l): void { \Agreed\shown([$a, $b, $c, $d, $e, $f, $g, $h, $i, $j, $k, $l]); }
class Id { /** @return non-empty-string */ public function __toString(): string { return 'a'; } }
class Id2 { /** @return lowercase-string */ public function __toString(): string { return 'a'; } }
/** @param array<string, int>|null $al
 * @param array<string, int> $p
 * @param SetO<Id, true> $st */
function c(Id $i, ?Id $n, Id2 $j, ?array $al, array $p, \SplObjectStorage $s): void {
  \Agreed\shown([(string) $i, strtolower((string) $i), (string) $n, (string) $j, "$i", $i . '', $p + $al, $al + $p]);
}
/** @template TNode of object
 * @template TValue
 * @param \SplObjectStorage<TNode, TValue> $storage
 * @param TNode $node */
function logW(\SplObjectStorage $storage, object $node): void {}
class H { /** @var \SplObjectStorage<Id, true> */ public \SplObjectStorage $o;
  /** @var \SplObjectStorage<Id, 5> */ public \SplObjectStorage $q;
  function a(Id $i): void { logW($this->o, $i); logW($this->q, $i); } }
class Tr {
  private function ft(array $t): string { return \implode("\n", \array_map(static function ($e, $i) {  $l = "#{$i} "; return $l . $e["function"]; }, $t, \array_keys($t))); }
  /** @param array<string,int> $t */
  function fu(array $t): void { $r = array_map(static fn($e, $i) => "$e$i", $t, array_keys($t)); $q = array_map(static fn(int $e, string $i): string => "$e$i", $t, array_keys($t)); $z = array_map(static fn(string $e, string $i): string => "$e$i", $t, array_keys($t)); }
  /** @param list<string> $l */
  function lo(array $l): void { [$a, $b] = $l; new Id3($a, $b); \Agreed\shown([$a, $b]); }
  /** @param lowercase-string $s */
  function low(string $s): void { $p = explode('::', $s, 2); if (!isset($p[1])) { return; } [$a, $b] = $p;  new Id3($a, $b);
    $r[strtolower("$a") . '::' . $b] = true; foreach ($r as $k => $_) { \Agreed\shown($k); lc($k); } }
}
/** @param lowercase-string $s */
function lc(string $s): void {}
class Id3 { /** @param lowercase-string $m */ function __construct(public string $c, public string $m) {} }
/** @param list<list<string>> $l
 * @param non-empty-list<list<string>> $n
 * @return array<string> */
function inter(array $l, array $n): array {  return array_intersect(...$l); }
/** @template T of object
 * @param class-string<T> $c */
function lo(mixed $a, mixed $c): void {}
/** @template T of object|null
 * @param class-string<T> $c */
function lon(mixed $a, mixed $c): void { lo($a, $c);  }
}
