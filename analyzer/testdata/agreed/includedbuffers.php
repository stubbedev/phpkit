<?php

namespace IncludedBuffers;

function kept(): string
{
    ob_start();
    echo 'text';

    return ob_get_clean();
}

function included(string $file): string
{
    ob_start();
    include $file;

    return ob_get_clean();
}

function required(string $file): string
{
    ob_start();
    require $file;

    return ob_get_clean();
}

function evaluated(string $code): string
{
    ob_start();
    eval($code);

    return ob_get_clean();
}

function restarted(string $file): string
{
    include $file;
    ob_start();

    return ob_get_clean();
}
