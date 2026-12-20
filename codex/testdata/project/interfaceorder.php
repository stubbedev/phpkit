<?php

namespace App;

interface Counted
{
    /** @return int */
    public function size();
}

/** @template T */
interface Measured
{
    /** @return T */
    public function size();
}

/** @implements Measured<string> */
abstract class CountedFirst implements Counted, Measured
{
}

/** @implements Measured<string> */
abstract class MeasuredFirst implements Measured, Counted
{
}
