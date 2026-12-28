<?php

namespace Buffersleftopen;

/** @return string */
function unknown(callable $c)
{
    ob_start();
    $c();

    return ob_get_clean();
}

function own(): void
{
    echo 1;
}

/** @return string */
function known()
{
    ob_start();
    own();

    return ob_get_clean();
}
