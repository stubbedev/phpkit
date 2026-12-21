<?php

namespace Strict\Castable;

/**
 * @template T
 * @param array<mixed> $explicit
 * @param array $implicit
 * @param array<T> $templated
 * @param list<int|T> $intsOrTemplated
 */
function castable(array $explicit, array $implicit, array $templated, array $intsOrTemplated): void
{
    echo implode(',', $explicit);
    echo implode(',', $implicit);
    echo implode(',', $templated);
    echo implode(',', $intsOrTemplated);
}
