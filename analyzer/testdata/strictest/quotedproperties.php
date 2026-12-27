<?php

namespace QuotedProperties;

final class Named
{
    public ?int $n = null;

    public function read(): int
    {
        if ($this->n !== null) {
            return $this->{'n'};
        }
        if ($this->{'n'} !== null) {
            return 1;
        }

        return 2;
    }

    public function write(): int
    {
        if ($this->n !== null) {
            $this->{'n'} = null;

            return $this->n;
        }

        return 1;
    }
}

function guarded(object $o): string
{
    if (property_exists($o, '$ref') && is_string($o->{'$ref'})) {
        return rtrim($o->{'$ref'}, '#');
    }
    if (property_exists($o, 'plain') && is_string($o->{'plain'})) {
        return $o->plain;
    }
    if (isset($o->{'with space'}) && is_string($o->{"with space"})) {
        return $o->{'with space'};
    }

    return $o->{'$other'};
}

function apart(object $o, string $ref): string
{
    if (property_exists($o, '$ref') && is_string($o->{'$ref'})) {
        return $o->$ref;
    }

    return '';
}

function overwritten(object $o): string
{
    if (property_exists($o, '$ref') && is_string($o->{'$ref'})) {
        $o->{'$ref'} = 5;

        return $o->{'$ref'};
    }

    return '';
}

interface Resolver
{
    public function resolve(string $uri): string;
}

function resolved(object $o, Resolver $r): void
{
    if (property_exists($o, '$ref') && is_string($o->{'$ref'})) {
        $ref = $r->resolve($o->{'$ref'});
        $o->{'$ref'} = $ref;
    }
}

function replacedAbove(object $o, object $other): string
{
    if (property_exists($o, 'a->b') && is_object($o->{'a->b'}) && property_exists($o->{'a->b'}, 'c') && is_string($o->{'a->b'}->c)) {
        $o->{'a->b'} = $other;

        return $o->{'a->b'}->c;
    }

    return '';
}
