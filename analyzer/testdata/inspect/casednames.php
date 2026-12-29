<?php

namespace CasedNames;

class Listed
{
}

class Behind
{
}

class_alias(Behind::class, 'CasedNames\Alias');

/**
 * @template T of object
 * @param string|class-string<T>|null $abstract
 * @return ($abstract is class-string<T> ? T : ($abstract is null ? int : mixed))
 */
function made(?string $abstract = null): mixed
{
    if ($abstract === null) {
        return 0;
    }

    return class_exists($abstract) ? new $abstract() : $abstract;
}

/** @param class-string $class */
function named(string $class): string
{
    return $class;
}

/** @return array<string, mixed> */
function names(): array
{
    return [
        'as declared' => made('CasedNames\Listed'),
        'in another case' => made('casednames\listed'),
        'of PHP itself' => made('arrayobject'),
        'an alias' => made('CasedNames\Alias'),
        'an alias in another case' => made('CasedNames\ALIAS'),
        'no class' => made('unlisted'),
        'taken' => [named('casednames\listed'), named('CasedNames\ALIAS')],
    ];
}
