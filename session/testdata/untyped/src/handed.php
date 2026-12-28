<?php

namespace Shop;

$handed = forwarded(new Price(1));
$amount = $handed[0]->amount();
