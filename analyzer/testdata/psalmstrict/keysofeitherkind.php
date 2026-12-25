<?php

namespace KeysOfEitherKind;

final class Rows
{
    /** @var array<int<0, max>, list<string>> */
    private array $rows = [];

    /** @var array<string, string> */
    private array $named = [];

    /** @param array<array-key, string> $lines */
    public function tested(array $lines): int
    {
        $found = 0;
        foreach ($lines as $position => $line) {
            if (isset($this->rows[$position])) {
                $found += \count($this->rows[$position]);
            }
            $found += \strlen($this->named[$position] ?? $line);
        }

        return $found;
    }

    /** @param array<array-key, string> $lines */
    public function assigned(array $lines): string
    {
        $text = '';
        foreach ($lines as $position => $line) {
            $this->named[$position] = $line;
            $text .= $this->named[$position];
        }

        return $text;
    }
}

function constants(int $code, string ...$passed): string
{
    $names = ['code', 'severity', 'message'];
    $text = (string) $code;
    foreach ($passed as $i => $value) {
        $text .= $names[$i] . $value;
    }

    return $text;
}

/** @param list<string> $passed */
function positions(array $passed): string
{
    $names = ['code', 'severity', 'message'];
    $text = '';
    foreach ($passed as $i => $value) {
        $text .= ($names[$i] ?? '') . $value;
    }

    return $text;
}

/** @param array<array-key, string> $given */
function parts(string $json, array $given): string
{
    $parts = explode('"', $json);
    $split = preg_split('/"/', $json);
    $text = '';
    foreach ($given as $i => $value) {
        $text .= $parts[$i] . $value;
        $text .= $split === false ? '' : $split[$i];
    }

    return $text;
}

/** @param array<array-key, string> $given */
function mixedKeys(array $given): string
{
    $known = ['a' => 'x', 'b' => 'y', 3 => 'z'];
    $text = '';
    foreach ($given as $key => $value) {
        $text .= ($known[$key] ?? '') . $value;
        if (\array_key_exists($key, $known)) {
            $text .= $known[$key];
        }
    }

    return $text;
}

/** @param list<string> $list */
function declared(array $list, int|string $key, int $position): string
{
    return $list[$key] . $list[$position];
}

/**
 * @template TKey of array-key
 */
final class Keyed
{
    /** @param array<TKey, string> $items */
    public function __construct(public array $items)
    {
    }
}

/** @return Keyed<array-key> */
function kept(string ...$items): Keyed
{
    return new Keyed($items);
}
