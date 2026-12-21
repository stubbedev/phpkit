<?php

namespace Inspect\SiblingOffsets;

class Holder
{
    /** @var array<mixed> */
    public array $values = [];

    public function write(): void
    {
        if (is_string($this->values['a'])) {
            $this->values['b'] = 1;
            $kept = $this->values['a'];
        }
    }
}

function writes(array $e, \ArrayAccess $object, mixed $mixed, string $key): void
{
    if (is_string($e['a']) && is_int($e['b']) && is_int($e[3])) {
        $e['c'] = 1;
        $keptLiteral = $e['a'];
        $e[$key] = 1;
        $keptUnknown = $e['a'];
        unset($e['c']);
        $keptUnset = $e['a'];
        $e['b'] = 'x';
        $replaced = $e['b'];
        $e["a"] = 2;
        $requoted = $e['a'];
        $e['3'] = 'x';
        $renumbered = $e[3];
        $e['b']['x'] = 1;
        $nested = $e['b'];
    }
    if (is_string($object['a'])) {
        $object['b'] = 1;
        $forgotten = $object['a'];
    }
    if (is_string($mixed['a'])) {
        $mixed['b'] = 1;
        $keptMixed = $mixed['a'];
        $mixed[$key] = 1;
        $overwritten = $mixed['a'];
    }
}
