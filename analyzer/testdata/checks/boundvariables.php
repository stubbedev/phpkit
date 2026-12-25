<?php

declare(strict_types=1);

namespace BoundVariables;

function bound(\mysqli_stmt $statement): void
{
    $statement->bind_param('is', $id, $name);
    foreach ([1, 2] as $id) {
        $name = 'n' . $id;
        $statement->execute();
    }
    mysqli_stmt_bind_param($statement, 'i', $later);
    $later = 3;
    $statement->execute();
}

function settled(): void
{
    settype($number, 'integer');
    mb_convert_variables('UTF-8', 'ASCII', $text);
}

function refused(): void
{
    sort($list);
    array_push($stack, 1);
    array_multisort($rows);
}

function read(): void
{
    echo strlen($missing);
    settype($known, $type);
}
