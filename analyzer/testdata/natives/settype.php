<?php
namespace NativeSettype;
class A { public ?int $v; public string $w; }
/** @param numeric-string $d */
function f(string $s, string $t, string $u, string $w, string $x, string $k, $d, A $o, A $p): void {
 settype($s, 'int'); var_dump($s); var_dump($s);
 settype($t, 'array'); var_dump($t); settype($u, 'boolean'); var_dump($u);
 settype($w, $k); var_dump($w); settype($x, 'null'); var_dump($x);
 settype($d, 'double'); var_dump($d);
 settype($o, 'object'); var_dump($o); settype($k, 'object'); var_dump($k);
 settype($p->w, 'int'); var_dump($p->w);
}
