<?php

$vendors = [];
foreach (['a', 'b'] as $i => $file) {
    $vendors[$i] = $this->isVendor($file);
}
foreach ($vendors as $i => $vendor) {
    $first = $vendors[$i];
}
