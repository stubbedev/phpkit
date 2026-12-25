<?php

namespace App\OffsetArguments;

/** @implements \ArrayAccess<int, string> */
final class Lines implements \ArrayAccess
{
    /** @var array<int, string> */
    private array $lines = [];

    /** @param int $offset */
    public function offsetExists(mixed $offset): bool { return isset($this->lines[$offset]); }

    /** @param int $offset */
    public function offsetGet(mixed $offset): string { return $this->lines[$offset] ?? ''; }

    /**
     * @param int|null $offset
     * @param string $value
     */
    public function offsetSet(mixed $offset, mixed $value): void
    {
        if ($offset === null) {
            $this->lines[] = $value;

            return;
        }
        $this->lines[$offset] = $value;
    }

    /** @param int $offset */
    public function offsetUnset(mixed $offset): void { unset($this->lines[$offset]); }
}

function fits(Lines $lines): void
{
    $lines[0] = 'a';
    $lines[] = 'b';
    echo $lines[0];
    if (isset($lines[1])) {
        unset($lines[1]);
    }
}

function read(Lines $lines): void
{
    echo $lines['first'];
}

function write(Lines $lines): void
{
    $lines['first'] = 'a';
}

function value(Lines $lines): void
{
    $lines[0] = 1;
}

function check(Lines $lines): bool
{
    return isset($lines['first']);
}

function coalesce(Lines $lines): string
{
    return $lines['first'] ?? '';
}

function remove(Lines $lines): void
{
    unset($lines['first']);
}

function appended(Lines $lines): void
{
    $lines[0] .= 'a';
}

function counted(Lines $lines): void
{
    $lines['first'] .= 'a';
}

function unknown(Lines $lines, mixed $key, mixed $value): void
{
    $lines[$key] = $value;
    echo $lines[$key];
}

/** @param \SplObjectStorage<\stdClass, int> $storage */
function stored(\SplObjectStorage $storage, \stdClass $object, string $name): void
{
    $storage[$object] = 1;
    $storage[$object] = $name;
    echo $storage[$object];
}

function unknownStored(mixed $object): void
{
    $visited = new \SplObjectStorage();
    if (isset($visited[$object])) {
        return;
    }
    $visited[$object] = true;
}

/** @param \ArrayObject<string, int> $counts */
function counts(\ArrayObject $counts, int $key): void
{
    $counts[$key] = 1;
    $counts['a'] = isset($counts['a']) ? $counts['a'] + 1 : 1;
}

/** @param Lines|array<int, string> $either */
function either(Lines|array $either): void
{
    $either['first'] = 'a';
}
