<?php

namespace ExtractedAtFileLevel;

/** @var array<string, mixed> $given */
$given = json_decode((string) file_get_contents('php://stdin'), true);
extract($given);

echo !empty($free->id) ? 'a' : 'b';
if (!empty($free->id)) {
    echo $free->name;
}
if (isset($other->id)) {
    echo $other->run();
}
$listed = function () use ($free) {
    return $free;
};
echo $listed()->name;
