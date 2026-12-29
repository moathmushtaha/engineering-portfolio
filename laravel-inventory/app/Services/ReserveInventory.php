<?php
declare(strict_types=1);
namespace App\Services;
use App\Models\Item;
use App\Models\Reservation;
use Illuminate\Support\Facades\DB;
use RuntimeException;

final class ReserveInventory
{
    public function handle(string $requestId,string $sku,int $quantity): ReservationResult
    {
        return DB::transaction(function () use ($requestId,$sku,$quantity) {
            // Lock the stock row before checking and updating availability.
            // Existing reservation IDs are globally unique across SKUs.
            $item = Item::query()->whereKey($sku)->lockForUpdate()->first();
            $existing = Reservation::query()->find($requestId);
            if ($existing !== null) {
                return $this->replay($existing,$sku,$quantity);
            }
            if ($item === null) {
                throw new ReservationProblem(404,'Item not found');
            }
            if ($item->available < $quantity) {
                throw new ReservationProblem(409,'Insufficient inventory');
            }

            // A different SKU may have been locked by a competing request
            // with this same key. The primary key arbitrates that race.
            $inserted = DB::table('reservations')->insertOrIgnore([
                'request_id'=>$requestId,'sku'=>$sku,'quantity'=>$quantity,
            ]);
            if ($inserted !== 1) {
                $existing = Reservation::query()->whereKey($requestId)->lockForUpdate()->first();
                if ($existing === null) {
                    throw new RuntimeException('Reservation was not inserted');
                }
                return $this->replay($existing,$sku,$quantity);
            }
            $changed = Item::query()->whereKey($sku)
                ->where('available','>=',$quantity)->decrement('available',$quantity);
            if ($changed !== 1) {
                throw new ReservationProblem(409,'Insufficient inventory');
            }
            return new ReservationResult($requestId,$sku,$quantity,true);
        },3);
    }
    private function replay(Reservation $existing,string $sku,int $quantity): ReservationResult
    {
        if ($existing->sku !== $sku || $existing->quantity !== $quantity) {
            throw new ReservationProblem(409,'Idempotency key reused with a different reservation');
        }
        return new ReservationResult($existing->request_id,$sku,$quantity,false);
    }
}
