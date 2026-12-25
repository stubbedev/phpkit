<?php
namespace Agreed\Fibers;
/** @param \Fiber<int, string, bool, float> $f */
function a(\Fiber $f, \Fiber $raw): void { $x = $f->start(1); $y = $f->resume('a'); $z = $f->getReturn(); $f->start('x'); $f->resume(5); $raw->start(1); }
function b(): void { $f = new \Fiber(function (int $a): string { $b = \Fiber::suspend('x'); return $b; }); $f->start(1); $q = $f->getReturn(); echo $q; $f->start(); $f->resume(1); $f->throw(new \Exception); }
class M { /** @var \WeakMap<\Fiber<mixed, mixed, mixed, mixed>, int> */ private \WeakMap $w; /** @var array<int, \Fiber> */ public array $fs = []; public function __construct() { $this->w = new \WeakMap; } public function g(): void { $f = \Fiber::getCurrent(); if ($f) { $this->w[$f] = 1; } } }
