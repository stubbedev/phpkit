<?php

namespace App\ScalarElementWrites;

class Held {
  /** @var array<string, string> */ public array $ss = [];
  /** @var array<string, int> */ public array $si = [];
  /** @var array<string, \Closure|string> */ public array $w = [];
  public function a2(string $k, string $l): void {
    $this->ss[$k][$l] = $l;
  }
  public function a4(string $k, string $l): void {
    $this->si[$k][] = $l;
  }
  /** @param array<string, int> $w */
  public function a5(string $k, string $l, array $w): void {
    $w[$k][] = $l;
    $z = $this->ss; $z[$k][] = $l;
  }
  public function a6(string $k, string $l): void {
    $this->w[$k][] = $l;
  }
  public function a7(string $k, string $l): void {
    $this->si['x'][] = $l;
  }
  public function a8(string $k, string $l): void {
    $this->ss['x'][$l] = $l;
  }
}
