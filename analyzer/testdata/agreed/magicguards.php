<?php
namespace Agreed\Magicguards;
class M { function __call($a, $b) { return 1; } public static function __callStatic($a, $b) { return 1; }
 function x() { $z = method_exists($this, 'middleware') ? $this->middleware() : [];
   $m = $this->g ?? (method_exists($this, 'mg') ? $this->mg() : null);
   return method_exists($this, 'envelope') && match ($z) { 1 => $this->envelope()->a(), default => 2 }; }
 function y() { if (method_exists($this, 'foo')) { $this->foo(); } if (! method_exists($this, 'foo')) { return; } $this->foo(); }
 private ?int $g = null;
 function __sleep() { return []; } function __debugInfo() { return []; } function __serialize() { return []; }
}
class N { /** @var M */ public $m; protected $k;
 /** @param M $c */ function c($c) { return method_exists($c, 'iso') ? $c->iso() : 1; }
 function d() { return method_exists($this->m, 'iso') ? $this->m->iso() : 1; }
 function e(M $m) { return method_exists($m, 'iso') ? $m->iso() : $m->iso(); }
}
class P { function h(P $p) { return method_exists($p, 'iso') ? $p->iso() : 1; } function __debugInfo(): array { return []; } }
interface I { public function __debugInfo(); public function __sleep(); }
