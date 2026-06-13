package pet

import (
	"testing"
	"time"
)

// ============================================================================
// 这些测试把"数值校准目标"编码成可执行的断言。
// 当前部分测试【预期会失败】—— 这正是 CLAUDE.md P1 校准任务要修的。
// 调完 state.go 的衰减常量后,这些测试应全绿。
// ============================================================================

// 一只性格中庸的宠物,便于测试。
func midPet() *SaveData {
	return &SaveData{
		Personality: Personality{
			Kindness: 0.5, Stability: 0.5, Sincerity: 0.5,
			Loyalty: 0.5, Empathy: 0.5, Energy: 0.5, Gluttony: 0.5,
		},
		Faction: Faction{Alignment: FactionAngel, Transition: 1.0},
		Stats: Stats{
			Hunger: 80, Mood: 80, Cleanline: 100, Health: 100,
			Energy: 90, Intimacy: 50, AgeDays: 5, Alive: true,
		},
	}
}

// 校准目标 1:正常上班族每天照顾 3 次,养 30 天,宠物应存活且健康。
func TestCalibration_NormalCareKeepsPetAlive(t *testing.T) {
	s := midPet()
	for day := 0; day < 30; day++ {
		// 模拟一天:每 8 小时照顾一次(早/午/晚)
		for feed := 0; feed < 3; feed++ {
			s.Stats.Tick(8*time.Hour, s.Personality, s.Faction)
			if !s.Stats.Alive {
				t.Fatalf("宠物在第 %d 天死亡 —— 衰减率太狠,需要校准 state.go", day)
			}
			// 照顾:喂饱 + 清理
			s.Stats.Hunger = 90
			s.Stats.Cleanline = 100
			s.Stats.PoopCount = 0
			s.Stats.Energy = 90
		}
	}
	if s.Stats.Health < 50 {
		t.Errorf("正常照顾 30 天后健康仅 %.0f,应保持健康(>50)", s.Stats.Health)
	}
}

// 校准目标 2:离线 48 小时,成体宠物应"难受"但【不应死亡】。
func TestCalibration_TwoDaysOfflineShouldNotKill(t *testing.T) {
	s := midPet()
	s.Stats.AgeDays = 20 // 成体

	msg := s.Stats.SettleOffline(
		time.Now().Add(-48*time.Hour), time.Now(),
		s.Personality, s.Faction,
	)

	if !s.Stats.Alive {
		t.Errorf("离线 48 小时后宠物死亡 —— 太严苛。成体应能扛过两天冷落(虽然会饿病)。当前需校准。")
	}
	if msg == "" {
		t.Errorf("离线 48 小时应产生'告状'文本,实际为空")
	}
	t.Logf("离线 48h 后状态: 饥饿%.0f 健康%.0f,告状: %q",
		s.Stats.Hunger, s.Stats.Health, msg)
}

// 验证:完全长期忽视【应该】导致死亡(死亡机制必须真实存在)。
func TestNeglect_LongTermShouldKill(t *testing.T) {
	s := midPet()
	// 整整 10 天完全不管
	s.Stats.Tick(10*24*time.Hour, s.Personality, s.Faction)
	if s.Stats.Alive {
		t.Errorf("完全忽视 10 天宠物仍存活 —— 死亡机制失效,关心必须有代价")
	}
}

// 验证:性格漂移极慢(单次互动不能造成大变化)。
func TestDrift_IsSlow(t *testing.T) {
	p := Personality{Kindness: 0.5}
	before := p.Kindness
	p.DriftFromCare(ActionComfort, Faction{Alignment: FactionAngel})
	delta := p.Kindness - before
	if delta > 0.02 {
		t.Errorf("单次安慰使善良度变化 %.4f,太快了 —— 性格应缓慢漂移而非骤变", delta)
	}
	if delta <= 0 {
		t.Errorf("安慰应略微提升善良度,实际变化 %.4f", delta)
	}
}

// 验证:阵营切换有转化期,不是瞬间生效。
func TestFaction_SwitchHasTransition(t *testing.T) {
	f := Faction{Alignment: FactionAngel, Transition: 1.0}
	f.Switch(FactionDemon)
	if f.Transition != 0.0 {
		t.Errorf("切换阵营后转化进度应归零,实际 %.2f", f.Transition)
	}
	// 推进 1 天,不应完成(设计约 3 天)
	f.ApplyTransition(24 * time.Hour)
	if f.Transition >= 1.0 {
		t.Errorf("转化 1 天就完成了,应约需 3 天")
	}
}

// 验证:反复横跳解锁混沌形态彩蛋。
func TestFaction_ChaosUnlock(t *testing.T) {
	f := Faction{Alignment: FactionAngel, Transition: 1.0}
	for i := 0; i < 6; i++ {
		if i%2 == 0 {
			f.Switch(FactionDemon)
		} else {
			f.Switch(FactionAngel)
		}
	}
	if f.Alignment != FactionChaos {
		t.Errorf("横跳 6 次后应解锁混沌形态,实际 %s", f.Alignment)
	}
}
