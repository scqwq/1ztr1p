export function visitLodgings(v) {
  if (Array.isArray(v.lodgings)) return v.lodgings;
  if (!v.hotel && !v.hotel_address && !v.check_in && !v.check_out && !v.hotel_cost) return [];
  return [{
    id: "legacy", from: v.arrive?.slice(0, 10), to: v.leave?.slice(0, 10), hotel: v.hotel,
    lodging_mode: v.lodging_mode, hotel_address: v.hotel_address, hotel_poi: v.hotel_poi,
    hotel_point: v.lodging_mode ? v.hotel_point : undefined,
    check_in: v.check_in, check_out: v.check_out, cost: v.hotel_cost,
  }];
}
