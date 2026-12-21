<?php

namespace VarTagNameless;

function nameless(): void
{
    /** @var string */
    $label = 1;
    /** @var int */
    $count = 1;
    /**
     * @var int
     * @var string
     */
    $both = 1;
    /** @var string */
    echo $label, $count, $both;
}

/** @return mixed */
function anything()
{
    return 1;
}

function chained(): void
{
    /** @var int */
    $first = $second = anything();
    $first->value();
    $second->value();
}
