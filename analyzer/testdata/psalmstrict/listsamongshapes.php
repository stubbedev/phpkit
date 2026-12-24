<?php

namespace ListsAmongShapes;

/** @param array{string, int}|list<array{0: string, 1?: int}> $params */
function first(array $params): void
{
    echo \is_string($params[0]) ? 1 : 2;
}

/** @param array{string}|non-empty-list<string> $params */
function filled(array $params): void
{
    echo $params[0];
}

/** @param array{name: string}|array<string, string> $params */
function named(array $params): void
{
    echo $params['name'];
}

/** @param array{string, int}|list<array{0: string, 1?: int}> $params */
function checked(array $params): void
{
    if (isset($params[0])) {
        echo \is_string($params[0]) ? 1 : 2;
    }
}
