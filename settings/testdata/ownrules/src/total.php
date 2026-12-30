<?php
namespace App;
function total(string $a, ?\DateTime $at): string { return (string) $a . $at->format("Y") . nowhere(); }
