<?php
namespace Agreed\Issetorder;
class Tr { public function getName(): ?string { return null; } } function rbp(Tr $v, array $b): mixed { $name = $v->getName(); if (isset($name, $b[$name = 'x'.$name])) { return $b[$name]; } return null; }
class N { public ?N $n = null; public ?int $i = null; public int $z = 1; /** @var array<string, ?N> */ public array $m = []; }
function a(?N $x): void { if (isset($x, $x->i)) { echo $x->i; } if (isset($x, $x->z)) { echo 1; } if (isset($x->n, $x->n->i)) { echo $x->n->i; } }
function b(?N $x, ?N $y): void { if (isset($x->z, $x)) { echo 1; } if (isset($y) && isset($y->z)) { echo 1; } }
/** @param array{a?: array{b: int}} $o */
function c(array $o): void { if (isset($o['a'], $o['a']['b'])) { echo 1; } if (isset($o['a']['b'])) { echo 1; } if (isset($o['a']['b'], $o['a'])) { echo 1; } }
/** @param array<string, N> $l */
function d(array $l, string $k): void { if (isset($l[$k], $l[$k]->i)) { echo $l[$k]->i; } if (isset($l[$k], $l[$k]->z)) { echo 1; } }
function e(): void { if (rand()) { $q = new N; } if (isset($q, $q->i)) { echo 1; } if (isset($q, $q->z)) { echo 1; } if (isset($u, $u->z)) { echo 1; } }
