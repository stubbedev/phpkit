<?php

declare(strict_types=1);

namespace App;

class Loops
{
    private int $seen = 0;

    /**
     * @return list<mixed>
     */
    public function all(): array
    {
        $out = [];
        foreach ([[], [1, 2, 3], [0, '2', null], ['a' => 5]] as $items) {
            $out[] = [
                $this->has($items, 2), $this->hasLoose($items, 2), $this->lacks($items), $this->any($items, 1), $this->every($items), $this->find($items), $this->key($items),
                $this->counted($items), $this->later($items), $this->passed(new \ArrayIterator($items)), $this->documented($items), $this->arguments($items),
                $this->computed($items), $this->referred($items), $this->varies($items), $this->commented($items), $this->untrue($items),
            ];
        }

        return [...$out, $this->seen];
    }

    /** @param array<mixed> $items */
    private function has(array $items, int $wanted): bool
    {
        foreach ($items as $item) {
            if ($item === $wanted) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function hasLoose(array $items, int $wanted): bool
    {
        foreach ($items as $item) {
            if ($wanted == $item) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function lacks(array $items): bool
    {
        foreach ($items as $item) {
            if ($item === 'a') {
                return false;
            }
        }

        return true;
    }

    /** @param array<mixed> $items */
    private function any(array $items, int $least): bool
    {
        foreach ($items as $item) {
            if (is_int($item) && $item > $least) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function every(array $items): bool
    {
        foreach ($items as $key => $item) {
            if ($item === null || $key === 'a') {
                return false;
            }
        }

        return true;
    }

    /** @param array<mixed> $items */
    private function find(array $items): mixed
    {
        foreach ($items as $item) {
            if ($item > 1) {
                return $item;
            }
        }

        return null;
    }

    /** @param array<mixed> $items */
    private function key(array $items): mixed
    {
        foreach ($items as $key => $item) {
            if ($this->look($item)) {
                return $key;
            }
        }

        return null;
    }

    private function look(mixed $item): mixed
    {
        $this->seen++;

        return $item;
    }

    /** @param array<mixed> $items */
    private function counted(array $items): bool
    {
        $n = 0;
        foreach ($items as $item) {
            if ($item && ++$n > 1) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function later(array $items): mixed
    {
        $item = 'none';
        foreach ($items as $item) {
            if ($item === 7) {
                return true;
            }
        }

        return false;
    }

    /** @param iterable<mixed> $items */
    private function passed(iterable $items): bool
    {
        foreach ($items as $item) {
            if ($item === 2) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function documented($items): bool
    {
        foreach ($items as $item) {
            if ($item === 2) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function arguments(array $items): bool
    {
        foreach ($items as $item) {
            if ($item === func_num_args()) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function computed(array $items): bool
    {
        foreach ($items as $item) {
            if ($item === $this->seen++) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function referred(array $items): bool
    {
        foreach ($items as &$item) {
            if ($item === 2) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function varies(array $items): bool
    {
        foreach ($items as $key => $item) {
            if ($item === $key) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function commented(array $items): bool
    {
        foreach ($items as $item) {
            // two is enough
            if ($item === 2) {
                return true;
            }
        }

        return false;
    }

    /** @param array<mixed> $items */
    private function untrue(array $items): mixed
    {
        foreach ($items as $item) {
            if ($item === 2) {
                return true;
            }
        }

        return null;
    }
}
