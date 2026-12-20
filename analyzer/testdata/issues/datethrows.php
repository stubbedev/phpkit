<?php

namespace App\DateThrows;

function created(): ?\DateTimeImmutable
{
    try {
        return new \DateTimeImmutable('2024-01-31 12:30');
    } catch (\Exception $e) {
        return null;
    }
}

function relative(): ?\DateTime
{
    try {
        return new \DateTime('+1 day -2 hours');
    } catch (\Exception $e) {
        return null;
    }
}

function keyword(): ?\DateTime
{
    try {
        return new \DateTime('tomorrow');
    } catch (\Exception $e) {
        return null;
    }
}

function malformed(): ?\DateTime
{
    try {
        return new \DateTime('not a date');
    } catch (\Exception $e) {
        return null;
    }
}

function dynamic(string $text): ?\DateTime
{
    try {
        return new \DateTime($text);
    } catch (\Exception $e) {
        return null;
    }
}

function moved(\DateTimeImmutable $date): ?\DateTimeImmutable
{
    try {
        return $date->modify('-3 weeks');
    } catch (\DateMalformedStringException $e) {
        return null;
    }
}

function interval(): ?\DateInterval
{
    try {
        return new \DateInterval('P1DT12H');
    } catch (\Exception $e) {
        return null;
    }
}

function badInterval(): ?\DateInterval
{
    try {
        return new \DateInterval('P1X');
    } catch (\Exception $e) {
        return null;
    }
}

function spoken(): ?\DateInterval
{
    try {
        return \DateInterval::createFromDateString('2 days');
    } catch (\DateMalformedIntervalStringException $e) {
        return null;
    }
}

function zone(): ?\DateTimeZone
{
    try {
        return new \DateTimeZone('UTC');
    } catch (\Exception $e) {
        return null;
    }
}

function offset(): ?\DateTimeZone
{
    try {
        return new \DateTimeZone('+05:30');
    } catch (\Exception $e) {
        return null;
    }
}

function document(): ?\SimpleXMLElement
{
    try {
        return new \SimpleXMLElement('<root/>');
    } catch (\Exception $e) {
        return null;
    }
}

function emptyDocument(): ?\SimpleXMLElement
{
    try {
        return new \SimpleXMLElement('<items></items>');
    } catch (\Exception $e) {
        return null;
    }
}
