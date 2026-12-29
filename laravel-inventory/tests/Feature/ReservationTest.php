<?php
declare(strict_types=1);
namespace Tests\Feature;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;
use Illuminate\Foundation\Testing\TestCase;

final class ReservationTest extends TestCase
{
    use RefreshDatabase;
    public function test_idempotent_reservation_and_conflicts(): void
    {
        DB::table('items')->insert(['sku' => 'DEMO-01', 'available' => 10]);
        $data = ['sku' => 'DEMO-01', 'quantity' => 3];
        $url = '/api/reservations';
        $key = ['Idempotency-Key' => 'sample-1'];
        $this->postJson($url, $data, $key)->assertCreated()->assertJsonPath('quantity', 3);
        $this->postJson($url, $data, $key)->assertOk()->assertJsonPath('quantity', 3);
        $this->postJson($url, ['sku'=>'DEMO-01','quantity'=>4], $key)->assertConflict();
        $this->postJson($url, ['sku'=>'DEMO-01','quantity'=>8], ['Idempotency-Key'=>'sample-2'])->assertConflict();
        $this->assertDatabaseHas('items',['sku'=>'DEMO-01','available'=>7]);
        $this->assertDatabaseCount('reservations',1);
    }
    public function test_validation_and_unknown_item(): void
    {
        $url = '/api/reservations';
        $key = ['Idempotency-Key'=>'sample-3'];
        $this->postJson($url,['sku'=>'UNKNOWN','quantity'=>1],$key)->assertNotFound();
        $this->postJson($url,['sku'=>'UNKNOWN','quantity'=>0],$key)->assertUnprocessable();
        $this->postJson($url,['sku'=>'UNKNOWN','quantity'=>1])->assertUnprocessable();
        $this->assertDatabaseCount('reservations',0);
    }
}
