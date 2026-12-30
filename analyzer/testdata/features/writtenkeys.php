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

/** @param array<string, float> $given */
function inAnItem(array $given): void
{
    $kept = [];
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept['all'][$key] = $value;
        } else {
            $kept['all'][$key] = $value;
        }
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function underAnyKey(array $given, string $group): void
{
    $kept = ['' => []];
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept[$group][$key] = $value;
            continue;
        }
        $kept[$group][$key] = $value;
    }
    dumpType($kept);
    dumpType($kept[$group]);
}

/** @param array<string, array<string, float>> $given */
function bothTested(array $given): void
{
    $kept = [];
    foreach ($given as $group => $items) {
        foreach ($items as $key => $value) {
            if (is_int($key)) {
                $kept[$group][$key] = $value;
            } else {
                $kept[$group][$key] = $value;
            }
        }
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function besideAList(array $given): void
{
    $kept = ['counted' => [1.5], 'all' => []];
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept['all'][$key] = $value;
        } else {
            $kept['all'][$key] = $value;
        }
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function countedInAnItem(array $given): void
{
    $kept = [];
    $count = 0;
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept['all'][$count++] = $value;
        } else {
            $kept['all'][$key] = $value;
        }
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function underNumbers(array $given, int $number): void
{
    $kept = [];
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept[$number][$key] = $value;
        } else {
            $kept[$number][$key] = $value;
        }
    }
    dumpType($kept);
}

/** @param array<string, float> $given */
function onlyIntegersInAnItem(array $given): void
{
    $kept = [];
    foreach ($given as $key => $value) {
        if (is_int($key)) {
            $kept['all'][$key] = $value;
        }
    }
    dumpType($kept);
}

/**
 * @param array<string, list<float>> $given
 * @param array<string, float> $named
 */
function listsUnderKeys(array $given, array $named, bool $counted): void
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
    $either = $counted ? ($kept['a'] ?? []) : $named;
    dumpType($either);
    $either = $named;
    foreach ($kept as $value) {
        $either = $counted ? $value : $named;
    }
    dumpType($either);
}
