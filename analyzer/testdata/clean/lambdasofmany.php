<?php

namespace LambdasOfMany;

class Holder
{
    public ?int $a = null;
    public ?int $b = null;
    public ?int $c = null;
    public ?int $d = null;
    public ?int $e = null;
    public ?int $f = null;
    public ?int $g = null;
    public ?int $h = null;
    public ?int $i = null;
    public ?int $j = null;
    public ?int $k = null;
    public ?int $l = null;
    public ?int $m = null;
    public ?int $n = null;
    public ?int $o = null;
    public ?int $p = null;
    public ?int $open = null;

    public function __construct(private readonly ?int $fixed) {}

    /**
     * @param list<int> $numbers
     * @return array<mixed>
     */
    public function each(array $numbers): array
    {
        if ($this->a === null || $this->b === null || $this->c === null || $this->d === null || $this->e === null || $this->f === null
            || $this->g === null || $this->h === null || $this->i === null || $this->j === null || $this->k === null || $this->l === null
            || $this->m === null || $this->n === null || $this->o === null || $this->p === null || $this->open === null || $this->fixed === null) {
            return [];
        }
        return [
            array_map(fn (int $number): int => $this->a + $number, $numbers),
            array_map(function (int $number): int {
                return $this->open + $number;
            }, $numbers),
            fn (int $number): int => $this->fixed + $number,
            function (int $number): int {
                return $this->fixed + $number;
            },
            array_map(function (int $number): bool {
                $first = $this->open === null;
                $this->open = null;
                return $first;
            }, $numbers),
        ];
    }

    /**
     * @param list<int> $numbers
     * @return array<mixed>
     */
    public function called(array $numbers): array
    {
        if ($this->a === null || $this->b === null || $this->c === null || $this->d === null || $this->e === null || $this->f === null
            || $this->g === null || $this->h === null || $this->i === null || $this->j === null || $this->k === null || $this->l === null
            || $this->m === null || $this->n === null || $this->o === null || $this->p === null || $this->open === null
            || !method_exists($this, 'added') || !method_exists($this, 'Other')) {
            return [];
        }
        return [
            array_map(fn (int $number) => $this->added($number), $numbers),
            array_map(function (int $number) {
                return $this->OTHER($number);
            }, $numbers),
            array_map([$this, 'added'], $numbers),
            array_map(fn (int $number) => \call_user_func([$this, 'added'], $number), $numbers),
        ];
    }
    /** @return array<mixed> */
    public function named(): array
    {
        $first = $this;
        $second = $this;
        $third = $second;
        $fourth = $this;
        $fifth = $this;
        $sixth = $this;
        $names = [$fourth, $fifth, $sixth];
        if ($first->a === null || $this->b === null || $this->c === null || $this->d === null || $this->e === null || $this->f === null
            || $this->g === null || $this->h === null || $this->i === null || $this->j === null || $this->k === null || $this->l === null
            || $this->m === null || $this->n === null || $this->o === null || $this->p === null || $this->open === null) {
            return $names;
        }
        return [
            fn (): array => [$third->a = null, $first->a === null],
            fn (): array => [$first->open = null, $third->open === null],
        ];
    }
}
