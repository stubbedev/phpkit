<?php

namespace DeadWrites\Redundant;

final class Redundant
{
    public ?\Closure $factory = null;
    public function show(mixed ...$values): void
    {
        echo count($values);
    }
    public function repeated(bool $b): int
    {
        $x = 1;
        if ($b) {
            $x = 1;
        }
        $y = 'a';
        $y = 'a';
        $this->show($y);
        return $x;
    }
    /** @param 1 $documented */
    public function documentedOnly(int $documented): int
    {
        $documented = 1;
        return $documented;
    }
    public function offsets(): void
    {
        $a = ['a' => 1, 'b' => ['c' => null]];
        $a['a'] = 1;
        $a['b']['c'] = null;
        $a['b']['c'] = 2;
        $this->show($a);
    }
    public function branches(array $values): void
    {
        $items = [];
        if ($this->factory !== null) {
            foreach ($values as $k => $v) {
                $items[$k] = $v;
            }
        } elseif (rand() > 3) {
            $items = [];
        }
        $this->show($items);
    }
    public function insideArguments(): string
    {
        $this->show($key = strval(rand()), $prefix = 'p:');
        return $key . $prefix;
    }
    public function ternary(bool $b, string $s): string
    {
        $t = $b ? 'x' : $s;
        return $t;
    }
    public function repeatedInLoop(): void
    {
        $last = null;
        foreach ([1, 2] as $n) {
            $last = null;
            if ($n > 1) {
                $last = $n;
            }
        }
        $this->show($last);
    }
}
