<?php

namespace TemplateObjects;

/** @template T of object
 * @param T $given */
function direct(object $given): void
{
    $given->bump();
}

/** @template T of object
 * @param T $given */
function nativeless($given): void
{
    $given->bump();
}

/** @template T of object
 * @param T $given */
function lambda(object $given): void
{
    (fn () => $given->bump())();
}

function plain(object $given): void
{
    $given->bump();
}

/** @template T of \ArrayObject
 * @param T $given */
function bounded(object $given): void
{
    $given->bump();
}

/** @template T of object
 * @param T $given */
function written(object $given): void
{
    $given->n = 5;
    $given->bump();
}

/** @template T of object
 * @param T|null $given */
function nullable(?object $given): void
{
    $given?->bump();
}

/** @template T of object
 * @param T $given */
function checked(object $given): void
{
    if (method_exists($given, 'bump')) {
        $given->bump();
    }
}

/** @template T of object
 * @param T|\Countable $given */
function oneOfTwo(object $given): void
{
    $given->bump();
}
