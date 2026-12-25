<?php

namespace NamesOfClasses;

/** @param class-string|string $either */
function named(string $class, string $either, string|object $given): void
{
    get_parent_class($class);
    get_class_methods($class);
    get_class_vars($class);
    get_parent_class($either);
    get_parent_class($given);
}

/** @param class-string $class */
function known(string $class, string $checked, object $object): void
{
    get_parent_class($class);
    get_parent_class(\ArrayObject::class);
    get_parent_class('ArrayObject');
    get_class_methods($object);
    get_class_methods($object::class);
    if (class_exists($checked)) {
        get_parent_class($checked);
    }
    if (interface_exists($checked) || enum_exists($checked) || trait_exists($checked)) {
        get_class_vars($checked);
    }
}
