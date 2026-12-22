<?php

namespace App\BuiltinProperties;

use DateInterval;
use DateTimeImmutable;
use DateTimeInterface;
use mysqli_driver;
use PDO;
use ReflectionClassConstant;
use SimpleXMLElement;
use SoapFault;
use stdClass;

final class Pause extends DateInterval
{
    public function negative(): bool
    {
        return $this->invert === 1;
    }

    public function weeks(): int
    {
        return $this->weeks;
    }
}

function parts(DateInterval $interval): string
{
    return $interval->y . $interval->m . $interval->d . $interval->h . $interval->i . $interval->s . $interval->f . $interval->invert;
}

function days(DateInterval $interval): int
{
    return $interval->days;
}

function elapsed(DateTimeInterface $from, DateTimeImmutable $to): int
{
    return $from->diff($to)->days;
}

function elapsedBetween(DateTimeInterface $from, DateTimeInterface $to): int
{
    return date_diff($from, $to)->days;
}

function inverted(DateInterval $interval): DateInterval
{
    $interval->invert = 1;
    $interval->d = 'two';

    return $interval;
}

function weeks(DateInterval $interval): int
{
    return $interval->weeks;
}

function fault(SoapFault $fault, ReflectionClassConstant $constant, mysqli_driver $driver): string
{
    return $constant->isFinal ? $fault->faultname : $driver->embedded;
}

function crates(stdClass $object, SimpleXMLElement $element): void
{
    echo $object->anything, $element->anything, $element->child->grandchild;
}

class Bag extends stdClass
{
}

function children(SimpleXMLElement $xml, Bag $bag): void
{
    $xml->title = 'text';
    $xml->title->count = 3;
    $xml->items = [1];
    $xml->date = new DateTimeImmutable();
    foreach ($xml->item as $item) {
        echo $item->title;
    }
    echo $bag->anything, SimpleXMLElement::$missing;
}

/** @return list<int> */
function attributes(): array
{
    return [PDO::SQLSRV_ATTR_ENCODING, PDO::PGSQL_TRANSACTION_IDLE, PDO::NO_SUCH_ATTRIBUTE];
}
