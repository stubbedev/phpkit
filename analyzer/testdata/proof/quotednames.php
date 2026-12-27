<?php

declare(strict_types=1);

namespace App\QuotedNames;

function named(object $o): int
{
    if (!isset($o->{'$ref'}, $o->{'a-b'}) || !is_string($o->{'$ref'}) || !is_string($o->{'a-b'})) {
        return 0;
    }
    $name = '$ref';
    $o->{$name} = 5;
    $kept = strlen($o->{'a-b'});

    return $kept + strlen($o->{'$ref'});
}

function aliased(object $o, object $other): int
{
    if (!isset($o->{'$ref'}, $o->{'a-b'}) || !is_string($o->{'$ref'}) || !is_string($o->{'a-b'})) {
        return 0;
    }
    $other->{'$ref'} = 5;
    $kept = strlen($o->{'a-b'});

    return $kept + strlen($o->{'$ref'});
}

function above(object $o, object $other): int
{
    if (!isset($o->{'a->b'}->c) || !is_object($o->{'a->b'}) || !is_string($o->{'a->b'}->c)) {
        return 0;
    }
    $o->{'a->b'} = $other;

    return strlen($o->{'a->b'}->c);
}
