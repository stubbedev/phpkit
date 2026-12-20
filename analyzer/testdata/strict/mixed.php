<?php

namespace App\Strict;

interface Options
{
    public function option(string $name): mixed;
}

final class Mixing
{
    private ?string $format = null;

    public function __construct(private Options $options)
    {
    }

    public function name(string $name): string
    {
        return $name;
    }

    public function declared(): string
    {
        return $this->name($this->options->option('a'));
    }

    public function truthy(): string
    {
        $value = $this->options->option('a');
        if ($value) {
            return $this->name($value);
        }
        return '';
    }

    public function nonNull(): string
    {
        $value = null;
        if (rand(0, 1)) {
            $value = $this->options->option('a');
        }
        if (null !== $value) {
            return $this->name($value);
        }
        return '';
    }

    public function server(): string
    {
        return $this->name($_SERVER['PHP_SELF']);
    }

    public function coalesced(): string
    {
        return $this->name($_SERVER['PHP_SELF'] ?? '');
    }

    public function stored(): ?string
    {
        $this->format = $this->options->option('format');
        return $this->format;
    }

    public function implicit(array $values): string
    {
        return $this->name($values['a']);
    }

    /** @param array{name?: string} $named */
    public function shaped(array $named): string
    {
        return $named['name'] ?? '';
    }

    public function nestedImplicit(): \Closure
    {
        return fn ($options) => $this->shaped(['name' => $options->name]);
    }

    public function nestedExplicit(): string
    {
        return $this->shaped(['name' => $this->options->option('name')]);
    }

    public function falsy(): string
    {
        $flag = $this->options->option('flag');
        if (!$flag) {
            return $this->name($flag);
        }
        return '';
    }

    /** @param list<mixed> $values */
    public function flipped(array $values): bool
    {
        return array_key_exists('a', array_flip($values));
    }

    /** @param mixed[] $declared */
    public function wrapped(array $declared, $untyped, bool $one): string
    {
        $all = $one ? [$untyped] : $declared;
        foreach ($all as $value) {
            return $this->name($value);
        }
        return '';
    }

    /** @param list<string> $names */
    public function names(array $names): int
    {
        return count($names);
    }

    /** @param mixed[] $declared */
    public function declaredArray(array $declared): int
    {
        return $this->names($declared);
    }

    public function checkedArray($untyped): int
    {
        if (is_array($untyped)) {
            return $this->names($untyped);
        }
        return 0;
    }

    public function called(callable $factory): string
    {
        return call_user_func($factory);
    }

    /** @param callable(): mixed $factory */
    public function calledMixed(callable $factory): string
    {
        return call_user_func($factory);
    }

    public function calledUnknown(mixed $factory): string
    {
        return call_user_func($factory);
    }

    public function widest($width, int $least): int
    {
        return max($width, $least);
    }

    public function widestMixed(mixed $width, int $least): int
    {
        return max($width, $least);
    }

    public function popped(string $text): string
    {
        $parts = preg_split('/,/', $text);

        return array_pop($parts);
    }

    public function poppedMixed(mixed $parts): string
    {
        return array_pop($parts);
    }

    public function absorbed(array $values, int $n): string
    {
        $value = $n > 0 ? $values['a'] : $this->options->option('a');
        return $this->name($value);
    }

    /** @param list<mixed> $declared */
    public function arrowInferred(array $declared, array $values): bool
    {
        return array_all($declared, fn ($value): bool => $this->name($value) !== '')
            && array_all($values, fn ($value): bool => $this->name($value) !== '');
    }

    public function castExplicit(mixed $value, $untyped): string
    {
        $cast = (array) $value;
        $plain = (array) $untyped;
        return $this->name($cast[0]) . $this->name($plain[0]);
    }

    public function offsetOfExplicit(): string
    {
        return $this->name($this->options->option('a')[0]);
    }

    public function forwarded(): string
    {
        return $this->name(...func_get_args());
    }

    public function absorbedSubtracted(mixed $declared, $untyped, bool $first): string
    {
        if ($untyped !== 'a') {
            return $this->name($first ? $declared : $untyped);
        }
        return '';
    }

    public function receivers(mixed $value, $untyped): int
    {
        $value->call();
        $value?->called();
        $value::callStatic();
        $value->written = 1;
        $seen = [$value->read, $value['offset'], isset($value['set']), $value['coalesced'] ?? null, isset($value->set)];
        foreach ($value as $item) {
            $seen[] = $item;
        }
        $untyped->call();
        $seen[] = $untyped['offset'];
        foreach ($untyped as $item) {
            $seen[] = $item;
        }
        return count($seen);
    }
}

/** @param array<string> $row */
function rowWidth(array $row): int
{
    return count($row);
}

function iteratedMixed(mixed $groups): int
{
    $width = 0;
    foreach ($groups as $row) {
        $width += rowWidth($row);
    }
    return $width;
}

function joinedMixed(mixed $value, string $text): string
{
    $text .= '?' . $value;
    $value .= 'x';
    return $text;
}

/**
 * @param array<mixed> $results
 */
function unionedMixed(mixed $explicit, array $keys, array $results, bool $pick): int
{
    $found = 0;
    foreach ($keys as $key) {
        if (!is_null($key)) {
            $either = $pick ? $key : $explicit;
            $found += array_key_exists($either, $results) ? 1 : 0;
        }
    }
    return $found;
}

function convertedMixed(mixed $value): string
{
    echo $value;
    $number = (int) $value + (float) $value;
    return "{$number}" . (string) $value;
}

function writtenMixed(mixed $value, array $rows, int $line, int $column): mixed
{
    $value[0] = 1;
    $value[0] = 2;
    $value[] = 3;
    $rows[$line][$column] = 4;
    return $rows[$line][$column] + $value[1];
}
