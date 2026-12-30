<?php

namespace spec\Shop;

class OrderSpec extends Base
{
    public function let(): void {}

    public function letGo(): void {}

    public function it_has_a_total(): void
    {
        $this->total()->shouldBe(0);
    }

    public function its_total_is_a_number(): void
    {
        $this->total()->shouldBeInt();
    }

    public function item(): void {}

    private function it_is_hidden(): void {}
}

class SecondSpec extends Base
{
    public function it_is_not_looked_at(): void {}
}
