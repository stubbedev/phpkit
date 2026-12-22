<?php

namespace DeadWrites\Loops;

class C
{
    /** @var array<int,int> */
    public array $items = [];
    public bool $stop = false;
    /** @var array<int, C> */
    protected $visitors = [];
    /** @return C|int|array<C>|null */
    function enter()
    {
        return null;
    }
    static function sw(string $h, string $n): bool
    {
        return true;
    }
    function key(): string
    {
        return 'a';
    }
    function shift(int $count): mixed
    {
        if ($count === 1) {
            return array_shift($this->items);
        }
        $results = [];
        foreach (range(1, min($count, 3)) as $item) {
            $results[] = array_shift($this->items);
        }
        return $results;
    }
    function shift2(int $count): mixed
    {
        $results = [];
        foreach (range(1, min($count, 3)) as $item) {
            $results[] = 1;
        }
        return $results;
    }
    function pk(): string
    {
        if (C::sw($key = $this->key(), $prefix = 'base64:')) {
            $key = C::sw($key, $prefix) ? 'a' : 'b';
        }
        return $key;
    }
    /** @param C[] $nodes */
    function trav(array $nodes): array
    {
        $do = [];
        foreach ($nodes as $i => $node) {
            $tc = true;
            $vi = -1;
            foreach ($this->visitors as $vi => $v) {
                $r = $v->enter();
                if ($r) {
                    if ($r instanceof C) {
                        $nodes[$i] = $node = $r;
                    } elseif (3 === $r) {
                        $do[] = [$i, []];
                        continue 2;
                    } elseif (4 === $r) {
                        $tc = false;
                        break;
                    }
                }
            }
            if ($tc) {
                echo 1;
            }
            for (; $vi >= 0; --$vi) {
                $v = $this->visitors[$vi];
                $v->enter();
            }
        }
        if (!empty($do)) {
            while (list($i, $rep) = array_pop($do)) {
                array_splice($nodes, $i, 1, $rep);
            }
        }
        return $nodes;
    }
    function trav2(array $nodes): void
    {
        foreach ($nodes as $i => $node) {
            $vi = -1;
            foreach ($this->visitors as $vi => $v) {
                $v->enter();
            }
            for (; $vi >= 0; --$vi) {
                echo 1;
            }
        }
        $z = [[1, 2]];
        while (list($i, $rep) = array_pop($z)) {
            echo $i, $rep;
        }
    }
}
