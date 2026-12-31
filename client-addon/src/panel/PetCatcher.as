package
{
    import flash.events.TimerEvent;
    import flash.system.ApplicationDomain;
    import flash.utils.Timer;

    public class PetCatcher
    {
        private static const TICK:int = 500;
        private static const WALK_EVERY:int = 5;
        private static const LEVEL_ABOVE:int = 5;

        public var species:String = "";
        public var picked:Object;
        public var autoTeleport:Boolean;
        public var amount:int = 5;
        public var triesPerBattle:int = 8;
        public var minHpPercent:int = 40;
        public var roam:Boolean = true;
        public var onStatus:Function;
        public var stage:Object;

        private var core:Object;
        private var predef:Object;
        private var viewManager:Object;
        private var hunter:Hunter;
        private var timer:Timer = new Timer(TICK);
        private var owned:Object;
        private var tried:int;
        private var ticks:int;
        private var restoreAuto:Boolean;

        public function PetCatcher(gameCore:Object, gameDomain:ApplicationDomain)
        {
            core = gameCore;
            hunter = new Hunter(core);
            predef = gameDomain.getDefinition("com.qeedoo.game.predef.GamePredef");
            viewManager = gameDomain.getDefinition("com.qeedoo.game.view.ViewManager");
            timer.addEventListener(TimerEvent.TIMER, onTick);
        }

        public function start():void
        {
            if (names().length == 0 || amount <= 0)
            {
                status("Hãy nhập tên pet và số con cần bắt.");
                return;
            }
            owned = {};
            for (var id:String in core.player.petList)
            {
                owned[id] = true;
            }
            tried = 0;
            ticks = 0;
            hunter.reset();
            var auto:Object = core.view.getUI(viewManager.PANEL_BATTLEAUTO);
            restoreAuto = auto != null && auto.auto;
            if (restoreAuto)
            {
                auto.stopAuto();
            }
            timer.start();
            status("Đang tìm " + species + "...");
        }

        public function stop(reason:String = "Đã dừng."):void
        {
            if (!timer.running)
            {
                return;
            }
            timer.stop();
            if (restoreAuto)
            {
                restoreAuto = false;
                AutoBattle.enable(core, viewManager, stage);
            }
            status(reason);
        }

        private function status(message:String):void
        {
            trace("[auto] " + message);
            if (onStatus != null)
            {
                onStatus(message);
            }
        }

        private function names():Array
        {
            var result:Array = [];
            for each (var part:String in species.split(","))
            {
                var name:String = part.replace(/^\s+|\s+$/g, "").toLowerCase();
                if (name.length > 0)
                {
                    result.push(name);
                }
            }
            return result;
        }

        private function wanted(name:String):Boolean
        {
            var lower:String = String(name).toLowerCase();
            if (picked != null)
            {
                return lower == String(picked.name).toLowerCase();
            }
            for each (var part:String in names())
            {
                if (lower.indexOf(part) >= 0)
                {
                    return true;
                }
            }
            return false;
        }

        private function caught():int
        {
            var count:int = 0;
            for (var id:String in core.player.petList)
            {
                if (!owned[id] && wanted(core.player.petList[id].name))
                {
                    count++;
                }
            }
            return count;
        }

        private function onTick(event:TimerEvent):void
        {
            try
            {
                step();
            }
            catch (error:Error)
            {
                trace("[auto] " + error.getStackTrace());
                stop("Dừng do lỗi: " + error.message);
            }
        }

        private function step():void
        {
            var player:Object = core.player;
            if (player == null || player.isDead)
            {
                stop("Dừng: nhân vật đã chết hoặc mất kết nối.");
            }
            else if (player.inBattle)
            {
                hunter.onBattle();
                fight();
            }
            else
            {
                tried = 0;
                var done:int = caught();
                if (done >= amount)
                {
                    stop("Xong: đã bắt đủ " + done + " con.");
                }
                else if (player.getPetNumAll() >= player.petMaxNum)
                {
                    stop("Dừng: đã hết chỗ chứa pet (" + player.getPetNumAll() + "/" + player.petMaxNum + "). Đã bắt " + done + ".");
                }
                else if (player.hpMax > 0 && player.currentHp * 100 < player.hpMax * minHpPercent)
                {
                    stop("Dừng: HP dưới " + minHpPercent + "%. Đã bắt " + done + "/" + amount + ".");
                }
                else if (roam && ++ticks % WALK_EVERY == 0)
                {
                    var away:Boolean = picked != null && player.posMapId != picked.mapId;
                    var spot:Object = away ? {"mapId":picked.mapId, "mapName":picked.mapName, "monster":species} : {"mapId":player.posMapId, "monster":species};
                    var failure:String = hunter.step(spot, autoTeleport, ignore);
                    if (failure != null)
                    {
                        stop(failure);
                    }
                    else
                    {
                        status("Đang tìm " + species + ": đã bắt " + done + "/" + amount + ".");
                    }
                }
            }
        }

        private function ignore(message:String):void
        {
        }

        private function fight():void
        {
            var battle:Object = core.view.getUI(viewManager.STAGE_BATTLE);
            if (battle == null || battle.cList == null)
            {
                return;
            }
            var playerTurn:Boolean = battle.cPlayerCmd != null && battle.cPlayerCmd.visible;
            var petTurn:Boolean = !playerTurn && battle.cPetCmd != null && battle.cPetCmd.visible;
            if (!playerTurn && !petTurn)
            {
                return;
            }
            var target:Object;
            var other:Object;
            for each (var view:Object in battle.cList)
            {
                if (view == null || !view.visible || !view.leftSide || view.isDead())
                {
                    continue;
                }
                if (wanted(view.gameObject.name) && view.gameObject.level - LEVEL_ABOVE <= core.player.level)
                {
                    target = view;
                }
                else
                {
                    other = view;
                }
            }
            var catching:Boolean = target != null && tried < triesPerBattle && caught() < amount && core.player.getPetNumAll() < core.player.petMaxNum;
            var enemy:Object = other != null ? other : target;
            if (playerTurn)
            {
                if (catching)
                {
                    tried++;
                    status("Bắt " + target.gameObject.name + " (lần " + tried + "), đã được " + caught() + "/" + amount + ".");
                    core.battle.battleCmd(target.battleId, predef.BATTLE_ACTION_CATCH);
                }
                else if (enemy != null)
                {
                    core.battle.battleCmd(enemy.battleId, predef.BATTLE_ACTION_ATTACK);
                }
            }
            else if (catching)
            {
                core.battle.battleCmd(-1, predef.BATTLE_ACTION_DEFENCE);
            }
            else if (enemy != null)
            {
                core.battle.battleCmd(enemy.battleId, predef.BATTLE_ACTION_ATTACK);
            }
        }
    }
}
