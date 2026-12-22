<?php
namespace Mixedoffsets;
class T {
 /** @var array<string, int> */ public array $c = [];
 /** @var array<string, array<int>> */ public array $n = [];
 /** @var array<int, int>|\ArrayObject<int, int> */ public $u = [];
 function f(mixed $m, array $plain, mixed $o): void {
  $plain[$m] = 1;
  $this->c[$m] = 1;
  $this->n[$m][] = 1;
  $this->n[$m][$m] = 1;
  $this->c[$m] += 1;
  $this->c[$m]++;
  $this->c[$m] ??= 1;
  $this->n[$m] ??= [];
  $this->u[$m] = 1;
  $o[$m] = 1;
  $z = []; $z[$m] = 2;
  [$z[$m], $a] = [1, 2];
  foreach ([1] as $z[$m]) {}
  unset($plain[$m]);
  $r = &$plain[$m];
  $y = []; $y['a'][$m] = 1;
  $this->c[1.5] = 1;
  $this->c[[]] = 1;
  preg_match('/a/', 'a', $plain[$m]);
  $e = ''; $e[$m] = 'a';
  $new[$m] = 1;
  static fn () => $plain[$m] = 2;
 }}
