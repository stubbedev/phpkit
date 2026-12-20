<?php

namespace App\UnserializeThrows;

function noClasses(string $data): mixed
{
    try {
        return unserialize($data, ['allowed_classes' => false]);
    } catch (\TypeError $e) {
        return null;
    } catch (\ValueError $e) {
        return null;
    }
}

function emptyList(string $data): mixed
{
    try {
        return unserialize($data, ['allowed_classes' => [], 'max_depth' => 10]);
    } catch (\TypeError $e) {
        return null;
    }
}

function someClasses(string $data): mixed
{
    try {
        return unserialize($data, ['allowed_classes' => ['App\Thing']]);
    } catch (\TypeError $e) {
        return null;
    } catch (\ValueError $e) {
        return null;
    }
}

function badName(string $data): mixed
{
    try {
        return unserialize($data, ['allowed_classes' => ['App Thing']]);
    } catch (\ValueError $e) {
        return null;
    }
}

function negativeDepth(string $data): mixed
{
    try {
        return unserialize($data, ['allowed_classes' => false, 'max_depth' => -1]);
    } catch (\ValueError $e) {
        return null;
    }
}

function withoutAllowed(string $data): mixed
{
    try {
        return unserialize($data, ['max_depth' => 3]);
    } catch (\TypeError $e) {
        return null;
    } catch (\ValueError $e) {
        return null;
    }
}

/** @param array{allowed_classes: false} $options */
function fromParameter(string $data, array $options): mixed
{
    try {
        return unserialize($data, $options);
    } catch (\ValueError $e) {
        return null;
    }
}

function noOptions(string $data): mixed
{
    try {
        return unserialize($data);
    } catch (\TypeError $e) {
        return null;
    } catch (\ValueError $e) {
        return null;
    }
}
