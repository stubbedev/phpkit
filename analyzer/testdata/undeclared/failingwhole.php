<?php

namespace Undeclared\FailingWhole;

function takesText(string $text): string { return $text; }
function named(array $names): string { return takesText($names); }
function given(array $names): string { return named($names); }

$failing = [static fn () => given([1])];
$right = [static fn () => takesText('a')];
