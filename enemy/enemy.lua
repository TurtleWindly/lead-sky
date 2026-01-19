local M = {}

function M.hit_by_bullet(go, sprite, health, damage)
	health = health - damage
	go.animate("#sprite", "tint", go.PLAYBACK_LOOP_PINGPONG, vmath.vector4(1, 0, 0, 1), go.EASING_LINEAR, 0.1, 0, function() end, 1)

	timer.delay(0.2, false, function()
		go.cancel_animations("#sprite", "tint")
		sprite.set_constant("#sprite", "tint", vmath.vector4(1, 1, 1, 1))
	end)
	return health
end

function M.mover(go, speed, dt)
	local current_pos = go.get_position()
	if current_pos.y <= 0 then
		go.delete()
	end
	local new_pos = vmath.vector3(current_pos.x, current_pos.y - speed * dt, current_pos.z)
	go.set_position(new_pos)
end

function M.check_alive(go, particlefx, msg, health, score, drop_chance, pos)
	if health <= 0 then
		go.delete()
		particlefx.play("#explosion")
		msg.post("hud#gameplay", "add_score", {score = score})
		msg.post("upgrader", "create_drop", {chance = drop_chance, pos = pos})
	end
end

return M