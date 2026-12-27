<?php

namespace PsalmStrict\CastKeys;

final class Keys
{
    /**
     * @param array<string, int> $all
     * @param array{x: int, y: int} $shape
     * @param \ArrayObject<string, int> $object
     */
    public function read(array $all, array $shape, \ArrayObject $object): void
    {
        foreach ($all as $key => $_) {
            echo (string) $key;
            foreach ([1, 2] as $_) {
                echo (string) $key;
            }
        }
        foreach ($shape as $key => $_) {
            echo (string) $key;
        }
        foreach ($object as $key => $_) {
            echo (string) $key;
        }
        foreach ($all as $key => $_) {
            $key .= 'x';
            echo (string) $key;
        }
    }

    /**
     * @param array<int|string, int> $all
     * @param iterable<string, int> $any
     * @param array<string, int> $named
     */
    public function tested(array $all, iterable $any, array $named): void
    {
        foreach ($all as $key => $_) {
            if (!is_int($key)) {
                echo (string) $key;
            }
        }
        foreach ($any as $key => $_) {
            echo (string) $key;
        }
        foreach ($named as $key => $_) {
            if ($key !== '') {
                echo (string) $key;
            }
        }
    }

    public function properties(object $of): void
    {
        foreach (get_object_vars($of) as $name => $_) {
            echo (string) $name;
        }
    }
}
