<?php

declare(strict_types=1);

namespace ClosureReturns;

final class Returns
{
    /** @param list<int> $list */
    public function handed(array $list, callable $callback, mixed $value, bool $on): void
    {
        array_map(fn (int $i) => $callback($i), $list);
        array_map(fn (int $i) => $value, $list);
        array_map(fn (int $i) => $i, $list);
        array_map(fn (int $i) => $on ? $value : $i, $list);
        array_map(fn (int $i) => $on ? $value : $callback($i), $list);
        array_map(fn (int $i) => $this->loose($i), $list);
        array_map(function (int $i) use ($value) {
            if ($i > 1) {
                return $value;
            }
        }, $list);
    }

    public function branch(bool $on): void
    {
        $this->run($on ? function ($line): void { echo 'x'; } : null);
        $this->run(function ($line): void { echo $line; });
    }

    /** @param null|callable(string): void $each */
    private function run(?callable $each): void
    {
        $each === null || $each('a');
    }

    /** @return mixed */
    private function loose(int $i)
    {
        return $i;
    }
}
