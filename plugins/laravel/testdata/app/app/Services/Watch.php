<?php
namespace App\Services;

interface Timed {}

class Steady implements Timed {}

class Watch extends Steady {}

class Bell extends Watch {}

class Sharp extends Bell {}
