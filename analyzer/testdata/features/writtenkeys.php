<?php

/** @param array<string, float> $given */
function inBothBranches(array $given): void
{
    $kept = [];
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept[$key] = $value;
        } else {
            $kept[$key] = $value;
        }
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function bySwitch(array $given): void
{
    $kept = [];
    foreach ($given as $key => $value) {
        switch (gettype($key)) {
            case 'integer':
                $kept[$key] = $value;
                break;
            default:
                $kept[$key] = $value;
        }
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function byMatch(array $given): void
{
    $kept = [];
    foreach ($given as $key => $value) {
        match (gettype($key)) {
            'integer' => $kept[$key] = $value,
            'string' => $kept[$key] = $value,
        };
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function continued(array $given): void
{
    $kept = ['first' => 0.5];
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept[$key] = $value;
            continue;
        }
        $kept[$key] = $value;
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function asLiterals(array $given): void
{
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept = [$key => $value];
        } else {
            $kept = [$key => $value];
        }
        dumpType($kept);
        dumpType(is_int($key) ? [$key => $value] : [$key => $value]);
    }
}

/** @param array<string, float> $given */
function counted(array $given): void
{
    $kept = [];
    $count = 0;
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept[$count++] = $value;
        } else {
            $kept[$key] = $value;
        }
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function appended(array $given): void
{
    $kept = $literal = [];
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept[$key] = $value;
            $literal = [$key => $value, $value];
        } else {
            $kept[$key] = $value;
            $kept[] = $value;
            $literal = [$key => $value];
        }
    }
    dumpType($kept);
    dumpType($literal);
}

/** @param array<string, float> $given */
function onlyIntegers(array $given): void
{
    $kept = [];
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept[$key] = $value;
        }
    }
    dumpType($kept);
}
