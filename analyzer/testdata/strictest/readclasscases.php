<?php

namespace ReadClassCases;

/** @return \StdClass */
function made()
{
    return new \stdClass();
}

function read(): void
{
    $o = made();
    foreach ($o->list ?? [] as $one) {
        echo gettype($one);
    }
    echo gettype($o->name);
}

function written(): \stdClass
{
    return new \StdClass();
}
