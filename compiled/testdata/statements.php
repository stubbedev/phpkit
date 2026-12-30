<html>
<?php foreach ($rows as $row): ?>
    <p><?= $row ?></p>
<?php endforeach ?>
<?php

function statements($a, array $list)
{
    static $cache = [
        1,
    ], $other;
    global $config;
    ['x' => $x, 'k' => [
        $y,
    ]] = $list;
    [
        $x,
        $y,
    ] = [
        $y,
        $x,
    ];
    $list[] = $list;
    $list['a']
        ['b'] ??= $a
        ?: $x;
    $a
        += 1;
    $$a = &$list[
        0
    ];
    unset(
        $x,
        $list['a']
    );
    if (
        $a > 1
        && isset(
            $list['a'],
            $y
        )
    ) {
        echo 'a',
            $a;
    } elseif (
        !$a
    ) {
        return;
    } else {
        $a++;
    }
    for (
        $i = 0;
        $i < 3;
        $i++
    ) {
        if ($i) {
            continue;
        }
        break;
    }
    do {
        $a--;
    } while (
        $a > 0
    );
    switch (
        $a
    ) {
        case 'a':
        case 'b':
            return 1;
        default:
            break;
        case 'c':
            $a = 2;
    }
    try {
        return @file(
            $a
        );
    } catch (
        \RuntimeException |
        \LogicException
    ) {
        $a = 1;
    } finally {
        $config = null;
    }
    foreach (
        $list as $key =>
        [
            'id' => $id,
        ]
    ) {
        yield $key
            => $id;
        yield from $list;
    }
    $text = match (
        true
    ) {
        $a === null => 1,
        $a
            > 2 => 2,
    };
    if (\PHP_VERSION_ID < 80000 || $a) {
        exit(
            1
        );
    }
    while (true) {
        $a = <<<TEXT
            a
            $a
            {$text}
            TEXT;
        goto end;
    }
    throw new \Exception();
    end:
    return empty($a)
        || $a instanceof \Countable
        || (int) $a;
}

function afterwards()
{
    return 1;
    echo 2;
}
