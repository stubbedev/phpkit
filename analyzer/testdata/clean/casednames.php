<?php

namespace Clean\CasedNames;

class Listed
{
}

/** @param class-string $class */
function named(string $class): string
{
    return $class;
}

/** @param class-string<Listed> $class */
function listed(string $class): Listed
{
    return new $class();
}

function load(): Listed
{
    echo named('clean\casednames\listed');
    return listed('clean\casednames\LISTED');
}
