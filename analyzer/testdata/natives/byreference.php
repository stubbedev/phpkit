<?php
namespace NativeOut;
/** @param-out positive-int $a */ function po(int &$a): void { $a = 1; }
function nd(&$a): void { $a = 1; }
function nt(int &$a): void { $a = 1; }
/** @param positive-int $a */ function dt(&$a): void { $a = 1; }
/** @template T @param T $v @param-out T $o */ function tp($v, &$o): void { $o = $v; }
/** @param list<string> $l @param positive-int $i */
function f(array $l, array $n, int $i, string $s): void {
 po($a); var_dump($a);
 nd($b); var_dump($b);
 nt($c); var_dump($c);
 dt($d); var_dump($d);
 tp($i, $e); var_dump($e);
 tp($s, $e); var_dump($e);
 sort($n); var_dump($n);
 sort($l); var_dump($l);
 array_push($l, 'a'); var_dump($l);
 array_push($n, 'a'); var_dump($n);
 $x = [1,2]; array_push($x, 3); var_dump($x);
 array_shift($x); var_dump($x);
 array_shift($l); var_dump($l);
 shuffle($x); var_dump($x);
 exec('a', $out, $code); var_dump($out); var_dump($code);
 str_replace('a', 'b', $s, $cnt); var_dump($cnt);
 preg_match('/a/', $s, $m); var_dump($m);
 is_callable($s, false, $cn); var_dump($cn);
}
