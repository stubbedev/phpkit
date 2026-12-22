<?php
namespace NativeFlow;
class A { public int $n = 1; /** @var list<int> */ public array $l = []; /** @var string */ public $s = ''; public ?A $a = null; public static ?int $st = null; /** @var positive-int|null */ public ?int $pn = null;
 /** @return positive-int|null */ public function pn(): ?int { return 1; }
 /** @param positive-int $i
 @param string $ds
 @param B $b */
 public function w(int $i, $ds, A $b, array $arr): void {
  $this->n = $i; var_dump($this->n);
  $this->s = $ds; var_dump($this->s);
  $this->s = 'x'; var_dump($this->s);
  $this->l = $arr; var_dump($this->l);
  $this->l[] = $i; var_dump($this->l);
  $this->l[0] = 1; var_dump($this->l);
  var_dump($this->l[0]);
  self::$st = $i; var_dump(self::$st);
  if ($this->pn !== null) { var_dump($this->pn); }
  if ($this->pn() !== null) { var_dump($this->pn()); }
  if ($b->a) { var_dump($b->a); var_dump($b->a->pn); }
  var_dump($b);
  $b->n = 5; var_dump($b->n);
  $this->n++; var_dump($this->n);
  $this->n += $i; var_dump($this->n);
 }
}
class B extends A {}
/** @param positive-int $i
 @param string $ds
 @param list<string> $l
 @param array{a:int,b?:string} $sh
 @param int|string $u
 @param A|null $o
 @param callable(positive-int): void $f
*/
function n(int $i, $ds, array $l, array $sh, $u, ?A $o, $f, int|string|null $nu): void {
 if (is_int($u)) { var_dump($u); } else { var_dump($u); }
 if ($u === 5) { var_dump($u); }
 if ($ds) { var_dump($ds); }
 if ($i > 3) { var_dump($i); } else { var_dump($i); }
 if ($o) { var_dump($o); } else { var_dump($o); }
 if ($o instanceof B) { var_dump($o); }
 if ($u instanceof A) { var_dump($u); }
 if (isset($sh['b'])) { var_dump($sh); var_dump($sh['b']); }
 if (is_string($nu) || is_int($nu)) { var_dump($nu); }
 if ($nu === null) { return; }
 var_dump($nu);
 if ($l) { var_dump($l); }
 if ($l !== []) { var_dump($l); var_dump($l[0]); }
 if (is_array($ds)) { var_dump($ds); }
 if (count($l) > 0) { var_dump($l); }
 if (in_array($ds, ['a','b'], true)) { var_dump($ds); }
 foreach ($l as $k => $v) { var_dump($k); var_dump($v); $l2[] = $v; $s = $v; }
 var_dump($l2 ?? null);
 var_dump($s ?? null);
 foreach ($sh as $k => $v) { var_dump($k); var_dump($v); }
 foreach ([1, $i] as $v) { var_dump($v); }
 $c = 0; while ($c < $i) { $c++; var_dump($c); } var_dump($c);
 $t = $i; for ($j = 0; $j < 10; $j++) { $t = $t + $i; var_dump($t); var_dump($j); } var_dump($t);
 $x = null; foreach ($l as $v) { $x = $x === null ? $v : $x . $v; } var_dump($x);
 if (rand(0,1)) { $z = $i; } else { $z = 'a'; } var_dump($z);
 if (rand(0,1)) { $z = $ds; } var_dump($z);
 $g = function (int $p, $q) use ($i, $ds, &$c) { var_dump($p); var_dump($q); var_dump($i); var_dump($ds); var_dump($c); $c = 'z'; }; var_dump($c);
 $h = fn($q) => [var_dump($i), var_dump($q), var_dump($ds)];
 array_map(function ($e) { var_dump($e); return 1; }, $l);
 array_map(fn(string $e) => var_dump($e), $l);
 [$p1, $p2] = $l; var_dump($p1);
 ['a' => $p3] = $sh; var_dump($p3);
 [$p4, $p5] = [$i, 'x']; var_dump($p4); var_dump($p5);
 /** @var non-empty-string $an */ $an = $ds; var_dump($an);
 /** @var positive-int $an */ $an = 5; var_dump($an);
 /** @var positive-int */ $an = rand(0, 5); var_dump($an);
 /** @var positive-int $i */ var_dump($i);
 $l[] = 'a'; var_dump($l);
 $l['k'] = $ds; var_dump($l); var_dump($l['k']);
 $sh['c'] = 1; var_dump($sh);
 $e = []; $e['a']['b'] = $i; var_dump($e); $e[] = $ds; var_dump($e);
 $i++; var_dump($i); $i .= 'a'; var_dump($i);
 $nn = null; $nn ??= $ds; var_dump($nn);
 static $sv = 1; var_dump($sv);
 global $gv; var_dump($gv);
 try { $r = $f(1); } catch (\RuntimeException $ex) { var_dump($ex); }
 unset($sh['a']); var_dump($sh);
 $y = $ref = $ds; var_dump($ref); $al = &$y; $al = 3; var_dump($y);
 preg_match('/a/', $ds, $m); var_dump($m); sort($l); var_dump($l);
 assert(is_string($u)); var_dump($u);
 var_dump($o?->n); var_dump($o?->a?->pn());
}
