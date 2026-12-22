<?php

class Base
{
    public const INHERITED = 1;
    public $inherited;
}

interface Contract
{
    public const PROMISED = 1;
}

class Interval extends Base implements Contract
{
    public $declared;
}

enum Side: string
{
    case Left = 'left';
}

interface UnitEnum {}
