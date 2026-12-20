<?php

namespace App\PrintfThrows;

function enough(string $name): string
{
    try {
        return sprintf('%s and %d', $name, 1);
    } catch (\ArgumentCountError $e) {
        return '';
    } catch (\ValueError $e) {
        return '';
    }
}

function missing(string $name): string
{
    try {
        return sprintf('%s and %d', $name);
    } catch (\ArgumentCountError $e) {
        return '';
    } catch (\ValueError $e) {
        return '';
    }
}

function positional(string $name): string
{
    try {
        return sprintf('%2$s %1$s', $name, 'x');
    } catch (\ArgumentCountError $e) {
        return '';
    }
}

function invalidFormat(string $name): string
{
    try {
        return sprintf('%y', $name);
    } catch (\ValueError $e) {
        return '';
    }
}

function starWidth(string $name, int $width): string
{
    try {
        return sprintf('%*s', 5, $name) . sprintf('%*s', $width, $name);
    } catch (\ValueError $e) {
        return '';
    }
}

function starLiteral(string $name): string
{
    try {
        return sprintf('%*s|%.*f', 5, $name, 2, 1.5);
    } catch (\ValueError $e) {
        return '';
    }
}

function negativePrecision(): string
{
    try {
        return sprintf('%.*g', -1, 1.5);
    } catch (\ValueError $e) {
        return '';
    }
}

function dynamicFormat(string $format): string
{
    try {
        return sprintf($format, 1);
    } catch (\ValueError $e) {
        return '';
    }
}

/** @param list<string> $names */
function unpacked(array $names): string
{
    try {
        return sprintf('%s', ...$names);
    } catch (\ArgumentCountError $e) {
        return '';
    }
}

function arrayValues(): string
{
    try {
        return vsprintf('%s-%s', ['a', 'b']);
    } catch (\ValueError $e) {
        return '';
    }
}

function arrayTooShort(): string
{
    try {
        return vsprintf('%s-%s', ['a']);
    } catch (\ValueError $e) {
        return '';
    }
}

/** @param list<string> $values */
function arrayUnknown(array $values): string
{
    try {
        return vsprintf('%s-%s', $values);
    } catch (\ValueError $e) {
        return '';
    }
}

function printed(): void
{
    try {
        printf('%d%%', 5);
    } catch (\ValueError $e) {
    }
}

/** @param resource $stream */
function streamed($stream): void
{
    try {
        fprintf($stream, '%s', 'x');
        vfprintf($stream, '%s', ['x']);
    } catch (\ValueError $e) {
    }
}

function longModifier(): string
{
    try {
        return sprintf('%ld %5.2f %\'*10s %-+05d', 1, 1.5, 'x', 2);
    } catch (\ValueError $e) {
        return '';
    } catch (\ArgumentCountError $e) {
        return '';
    }
}

function named(): string
{
    try {
        return sprintf(format: '%s', values: 'x');
    } catch (\ValueError $e) {
        return '';
    }
}

function noArgs(): string
{
    try {
        return sprintf('plain');
    } catch (\ArgumentCountError $e) {
        return '';
    }
}
