<?php
namespace Steppedproperties;
/** @property int<0, max> $magic */
class M { public function __get($n) { return 1; } public function __set($n, $v) {} }
class U {
  /** @var array<string, int<0, 5>> */
  private array $m = [];
  /** @var int<0, 5> */
  private int $p = 0;
  /** @var int<0, 5> */
  private static int $s = 0;
  /** @var array{a: int<0, 5>, b: string} */
  private array $sh = ['a' => 1, 'b' => ''];
  private ?U $u = null;
  private string $str = 'a';
  private int $plain = 0;
  /** @var array<int, string> */
  private array $strs = [];
  private int|string $is = 1;
  private readonly int $ro;
  private array $data = [];
  private int $n = 0;
  public function a(): void { $this->m['x']++; }
  public function b(): void { ++$this->sh['a']; }
  public function c(): void { self::$s++; }
  public function d(): void { --self::$s; }
  public function e(): void { $this->u?->p++; }
  public function g(): void { $this->str++; }
  public function h(): void { $this->plain++; $this->plain--; }
  public function i(string $k): void { $this->m[$k]--; }
  public function j(): void { if ($this->p > 0) { $this->p--; } if ($this->p < 5) { $this->p++; } }
  public function k(M $m): void { $m->magic--; }
  public function o(): void { preg_match('/a/', 'b', $this->strs); preg_match('/a/', 'b', $this->n); sort($this->m); ksort($this->m); array_push($this->strs, 1); array_unshift($this->strs, 'a'); }
  private function r(?int &$x): void {}
  /** @param-out string $x */
  private static function rs(int &$x): void {}
  private function rd(&$x): void {}
  public function t(): void { exec('ls', $this->data, $this->n); settype($this->str, 'int'); parse_str('a', $this->data); str_replace('a', 'b', 'c', $this->str); array_pop($this->strs); array_splice($this->strs, 0, 1, [1]); }
}
