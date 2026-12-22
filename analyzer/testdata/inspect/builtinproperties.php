<?php

namespace App\BuiltinProperties;

final class Feed extends \SimpleXMLElement {}

class Bag extends \stdClass {}

function interval(\DateInterval $interval, \DateTimeInterface $from): void
{
    echo $interval->days, $interval->f, $interval->y;
    echo $from->diff($from)->days, $from->diff($from)->d, date_diff($from, $from)->days;
}

/** @param \DateInterval&object{days: int, extra: string} $interval */
function shaped(\DateInterval $interval): void
{
    echo $interval->days, $interval->invert;
}

function crates(Bag $bag, \stdClass $object): void
{
    echo $bag->anything, $object->anything;
}

function children(\SimpleXMLElement $xml, Feed $feed): void
{
    echo $xml->title, $feed->title, $xml->title->text;
    $xml->title = 'text';
    $written = $xml->title;
    $xml->title->text = 3;
    $nested = $xml->title->text;
    foreach ($xml->item as $item) {
        $title = $item->title;
    }
}

function constants(): void
{
    $encoding = \PDO::SQLSRV_ATTR_ENCODING;
    $idle = \PDO::PGSQL_TRANSACTION_IDLE;
}

function enums(\UnitEnum $unit, \BackedEnum $backed, \Random\IntervalBoundary $boundary): void
{
    echo $unit->name, $backed->name, $backed->value, $boundary->name;
}
