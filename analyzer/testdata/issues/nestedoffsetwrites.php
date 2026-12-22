<?php

namespace App\NestedOffsetWrites;

final class Plain
{
}

class Open
{
}

/**
 * @implements \ArrayAccess<string, self>
 */
final class Data implements \ArrayAccess
{
    public function offsetExists(mixed $offset): bool
    {
        return true;
    }

    public function offsetGet(mixed $offset): self
    {
        return $this;
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
    }

    public function offsetUnset(mixed $offset): void
    {
    }
}

/**
 * @param array<string, int> $ints
 * @param array{a: int, b: string, c?: array<string, int>, o: Plain, f: false, n: null} $shape
 * @param array<int, Plain> $plain
 * @param array<int, Open> $open
 * @param array<int, object> $objects
 * @param array<int, string> $strings
 * @param array<int, array<int, int>> $nested
 * @param array<int, int|array<int, int>> $either
 */
function write(array $ints, array $shape, array $plain, array $open, array $objects, array $strings, array $nested, array $either, bool $flag): void
{
    $x = $ints; $x['k']['z'] = 1;
    $x = $ints; $x['k'][] = 1;
    $x = $ints; $x['k']['z'] ??= 1;
    $x = $ints; $x['k']['z'] .= 'a';
    $x = $ints; [$x['k']['z']] = [1];
    $x = $shape; $x['a']['z'] = 1;
    $x = $shape; $x['a']['z']['q'] = 1;
    $x = $shape; $x['c']['z']['r'] = 1;
    $x = $shape; $x['c']['z'] = 1;
    $x = $shape; $x['o']['z'] = 1;
    $x = $shape; $x['f']['z'] = 1;
    $x = $shape; $x['n']['z'] = 1;
    $x = $shape; $x['missing']['z'] = 1;
    $x = $plain; $x[0]['z'] = 1;
    $x = $plain; $x[][0] = 1;
    $x = $open; $x[0]['z'] = 1;
    $x = $objects; $x[0]['z'] = 1;
    $x = $strings; $x[0][1] = 'a';
    $x = $strings; $x[0]['z']['y'] = 1;
    $x = $nested; $x[0][1] = 1;
    $x = $nested; $x[0][1][2] = 1;
    $x = $either; $x[0][1] = 1;
    $x = $either; $x[0][1][2] = 1;
    $x = $flag; $x['a']['b'] = 1;
    $created['a']['b'] = 1;
}

function create(bool $flag): void
{
    $whole['a']['b'] = 1;
    if ($flag) {
        $maybe = [];
    }
    $maybe['a']['b'] = 1;
    $listed[$undefined]['b'] = 1;
    $joined['a']['b'] .= 'a';
    $defaulted['a']['b'] ??= 'a';
    [$taken['a']['b']] = [1];
    preg_match('/a/', 'b', $matches['a']['b']);
}

final class Collector
{
    /** @var array<string, mixed>|Data */
    private array|Data $data = [];

    /**
     * @param array<string, int> $arguments
     * @param array<string, int> $options
     */
    public function collect(array $arguments, array $options, int $code, bool $known): void
    {
        $this->data = ['code' => $code, 'known' => $known];
        foreach ($arguments as $name => $value) {
            if ($known) {
                $this->data['inputs'][$name] = $value;
            } else {
                $this->data['arguments'][$name] = $value;
            }
        }
        foreach ($options as $name => $value) {
            if ($known) {
                $this->data['inputs']['--' . $name] = $value;
            } else {
                $this->data['options'][$name] = $value;
            }
        }
    }

    /** @param array<string, int> $arguments */
    public function degrade(array $arguments): void
    {
        $data = ['code' => 1, 'known' => true];
        foreach ($arguments as $name => $value) {
            $data[$name] = [$value];
            $data['code']['z'] = 1;
        }
    }
}
