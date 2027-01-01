<?php

namespace DeepNevers;

final class Items
{
    public function count(): int
    {
        return 0;
    }
}

/** @return never */
function gives0()
{
    exit(1);
}

/** @return never */
function gives1()
{
    gives0();
}

/** @return never */
function gives2()
{
    gives1();
}

/** @return never */
function gives3()
{
    gives2();
}

/** @return never */
function gives4()
{
    gives3();
}

/** @return never */
function gives5()
{
    gives4();
}

/** @return never */
function gives6()
{
    gives5();
}

/** @return never */
function gives7()
{
    gives6();
}

/** @return never */
function gives8()
{
    gives7();
}

/** @return never */
function gives9()
{
    gives8();
}

/** @return never */
function gives10()
{
    gives9();
}

/** @return never */
function here()
{
    there();
}

/** @return never */
function there()
{
    here();
}

function deep(?Items $items): int
{
    if ($items === null) {
        gives10();
    }
    return $items->count();
}

function circular(?Items $items): int
{
    if ($items === null) {
        here();
    }
    return $items->count();
}
