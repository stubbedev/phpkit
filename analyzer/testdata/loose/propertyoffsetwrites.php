<?php

namespace App\PropertyOffsetWrites;

final class Holder {
    /** @var array{a: int, b: array{c: string}} */
    public array $shape = ['a' => 1, 'b' => ['c' => 'x']];
    /** @var array<string, array<string, int>> */
    public array $deep = [];
    /** @var array<string, int> */
    public array $flat = [];
    /** @var array<string, list<int>> */
    public static array $st = [];
    /** @var array<int, array<int, string>> */
    private array $ints = [];
    /** @var array<string, array<string, int>>|null */
    public ?array $nul = null;
    public ?self $next = null;
    public function a(): void { $this->shape['a'] = 'q'; }
    public function b(): void { $this->shape['b']['c'] = 5; }
    public function c(): void { $this->deep['x']['y'] = 'str'; }
    public function d(): void { $this->deep['x'][] = 'str'; }
    public function e(): void { $this->flat['x'] = 'str'; }
    public function f(): void { self::$st['x'][] = 'str'; }
    public function g(): void { self::$st['x'] = 'str'; }
    public function h(): void { $this->deep['x']['y'] = 5; }
    public function i(string $s, int $i, mixed $m): void { $this->ints[$i][$i] = $s; $this->ints[$s][$i] = $s; $this->ints[$i][$i] = $i; $this->ints[$i][] = $m; }
    public function i2(string $s, int $i): void { $this->ints[$s][$i] = $s; }
    public function i3(string $s, int $i): void { $this->ints[$i][$i] = $i; }
    public function i4(mixed $s, int $i): void { $this->ints[$i][$i] = $s; }
    public function i6(int $i): void { $this->ints[$i][$this->k()] = 5; }
    public function k(): int { return 1; }
    public function j(): void { $this->nul['x']['y'] = 'str'; }
    public function j2(): void { $this->nul['x']['y'] = 5; $this->nul['z'] = ['a' => 'b']; }
    public function l(): void { $this->next->deep['x']['y'] = 'str'; }
    public function m(self $o): void { $o->deep['x']['y'] = 'str'; $o->deep['x']['y'] = 1; $o->shape['b']['d'] = 1; }
    public function n(self $o): void { $o->deep['x']['y'] .= 'str'; }
    public function n3(self $o): void { $o->deep['x']['y']++; }
    public function n4(self $o): void { $o->shape['b']['c'] .= 'a'; [$o->deep['x']['y']] = ['s']; }
    public function n5(self $o): void { foreach ([1.5] as $o->deep['x']['y']) { } }
    public function n6(self $o): void { $this->shape['b'] = ['c' => 1]; $this->shape['b']['c'] = 'ok'; }
    public function n7(self $o, ?string $x, int|string $u): void { $this->shape['b']['c'] = $x; $this->deep['a']['b'] = $u; }
    public function n8(self $o, int $i): void { $this->ints[$i]['a']['b'] = 'x'; }
}
