<?php

namespace PsalmStrict\KeyConditions;

final class Keys
{
    /** @param array<string, int> $all */
    public function undecided(array $all, int $number, object $of): void
    {
        foreach ($all as $key => $_) {
            echo $key === 5 ? 'a' : 'b', 5 !== $key ? 'a' : 'b', $key === $number ? 'a' : 'b';
            echo is_int($key) ? 'a' : 'b', is_string($key) ? 'a' : 'b', is_numeric($key) ? 'a' : 'b';
            echo in_array($key, [5, 6], true) ? 'a' : 'b';
            echo match ($key) {
                5 => 'five',
                'a' => 'letter',
                default => $key,
            };
            switch ($key) {
                case 5:
                    echo 'five';
                    break;
                case 'a':
                    echo 'letter';
                    break;
                default:
                    echo $key;
            }
        }
        foreach (get_object_vars($of) as $name => $_) {
            echo $name === 5 ? 'a' : 'b';
        }
    }

    /** @param array<string, int> $all */
    public function after(array $all): int
    {
        $found = 0;
        foreach ($all as $key => $value) {
            if (!is_int($key)) {
                continue;
            }
            $found += $value;
        }
        foreach ($all as $key => $value) {
            if ($key === 5) {
                return $value;
            }
        }

        return $found;
    }

    /**
     * @param array<string, int> $all
     * @param array{x: int, y: int} $shape
     * @param \ArrayObject<string, int> $object
     * @param array<class-string, int> $classes
     */
    public function decided(array $all, array $shape, \ArrayObject $object, array $classes): void
    {
        foreach ($all as $key => $_) {
            echo $key === null ? 'a' : 'b', $key === 5.0 ? 'a' : 'b', is_float($key) ? 'a' : 'b', is_scalar($key) ? 'a' : 'b';
        }
        foreach ($shape as $key => $_) {
            echo $key === 5 ? 'a' : 'b';
        }
        foreach ($object as $key => $_) {
            echo $key === 5 ? 'a' : 'b', is_int($key) ? 'a' : 'b';
        }
        foreach ($classes as $key => $_) {
            echo is_int($key) ? 'a' : 'b';
        }
    }
}
