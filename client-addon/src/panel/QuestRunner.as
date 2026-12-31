package
{
    import flash.display.Stage;
    import flash.events.TextEvent;
    import flash.events.TimerEvent;
    import flash.net.Responder;
    import flash.system.ApplicationDomain;
    import flash.utils.Timer;

    public class QuestRunner
    {
        private static const STATE_CAN_FINISH:int = 104;
        private static const TALK_DISTANCE:int = 200;
        private static const MAX_ATTEMPTS:int = 3;
        private static const MAX_IDLE_WALKS:int = 8;
        private static const MAX_TRAVEL_TICKS:int = 4;

        public var minHpPercent:int = 40;
        public var minFreeSlots:int = 2;
        public var autoTeleport:Boolean;
        public var autoBattle:Boolean = true;
        public var onStatus:Function;
        public var onStopped:Function;
        public var stage:Stage;

        private var core:Object;
        private var predef:Object;
        private var viewManager:Object;
        private var links:Object;
        private var destination:String;
        private var hunter:Hunter;
        private var spots:Object = {};
        private var next:Object;
        private var nextSignature:String;
        private var done:Object = {};
        private var timer:Timer = new Timer(2500);
        private var waiting:Boolean;
        private var attempts:Object = {};
        private var lastPosition:String;
        private var idleWalks:int;

        public function QuestRunner(gameCore:Object, gameDomain:ApplicationDomain)
        {
            core = gameCore;
            hunter = new Hunter(core);
            predef = gameDomain.getDefinition("com.qeedoo.game.predef.GamePredef");
            viewManager = gameDomain.getDefinition("com.qeedoo.game.view.ViewManager");
            links = gameDomain.getDefinition("com.qeedoo.ui.utils.LinkEventUtil");
            timer.addEventListener(TimerEvent.TIMER, onTick);
        }

        public function get running():Boolean
        {
            return timer.running;
        }

        public function start():void
        {
            attempts = {};
            done = {};
            spots = {};
            next = null;
            nextSignature = null;
            hunter.reset();
            idleWalks = 0;
            lastPosition = null;
            destination = null;
            waiting = false;
            timer.start();
            enableAutoBattle();
            status("Đang chạy...");
        }

        public function stop(reason:String = "Đã dừng."):void
        {
            timer.stop();
            status(reason);
            if (onStopped != null)
            {
                onStopped();
            }
        }

        private function status(message:String):void
        {
            trace("[auto] " + message);
            if (onStatus != null)
            {
                onStatus(message);
            }
        }

        private function onTick(event:TimerEvent):void
        {
            try
            {
                var player:Object = core.player;
                if (player == null)
                {
                    stop("Dừng: mất kết nối nhân vật.");
                }
                else if (player.isDead)
                {
                    stop("Dừng: nhân vật đã chết.");
                }
                else if (player.hpMax > 0 && player.currentHp * 100 < player.hpMax * minHpPercent)
                {
                    stop("Dừng: HP dưới " + minHpPercent + "%.");
                }
                else if (!player.inBattle && player.getEmptyBagSlotNum() < minFreeSlots)
                {
                    stop("Dừng: túi chỉ còn " + player.getEmptyBagSlotNum() + " ô trống, hãy dọn túi.");
                }
                else if (player.inBattle)
                {
                    hunter.onBattle();
                    enableAutoBattle();
                }
                else if (!waiting)
                {
                    waiting = core.remote.call("initQuestManager", new Responder(onQuests, onFault));
                }
            }
            catch (error:Error)
            {
                trace("[auto] " + error.getStackTrace());
                stop("Dừng do lỗi: " + error.message);
            }
        }

        private function enableAutoBattle():void
        {
            if (autoBattle)
            {
                AutoBattle.enable(core, viewManager, stage);
            }
        }

        private function onFault(info:Object):void
        {
            waiting = false;
            stop("Dừng: server báo lỗi.");
        }

        private function onQuests(result:Object):void
        {
            waiting = false;
            if (!running)
            {
                return;
            }
            try
            {
                decide(result);
            }
            catch (error:Error)
            {
                trace("[auto] " + error.getStackTrace());
                stop("Dừng do lỗi: " + error.message);
            }
        }

        private function decide(result:Object):void
        {
            var unfinished:Array = [];
            var signature:String = String(core.player.level);
            for (var key:String in result.q)
            {
                signature += "," + key;
                var template:Object = quest(Number(key));
                if (template == null || !isMain(template))
                {
                    continue;
                }
                if (result.q[key].st == STATE_CAN_FINISH)
                {
                    hunter.reset();
                    nextSignature = null;
                    finish(Number(key), template);
                    return;
                }
                unfinished.push(Number(key));
            }
            unfinished.sort(Array.NUMERIC);
            if (hunt(unfinished))
            {
                return;
            }
            if (signature != nextSignature)
            {
                nextSignature = signature;
                next = nextQuest();
            }
            if (next != null)
            {
                nextSignature = null;
                take(next);
            }
            else if (unfinished.length > 0)
            {
                var names:Array = [];
                for each (var id:Number in unfinished)
                {
                    names.push(quest(id).name);
                }
                stop("Dừng: cần tự làm: " + names.join(", ") + ".");
            }
            else
            {
                stop("Dừng: hết nhiệm vụ nhận được, cần lên cấp.");
            }
        }

        private function hunt(ids:Array):Boolean
        {
            for each (var id:Number in ids)
            {
                if (spots[id] === undefined)
                {
                    askSpot(id);
                    return true;
                }
                if (spots[id].npcId)
                {
                    challenge(id, Number(spots[id].npcId));
                    return true;
                }
                if (spots[id].flag)
                {
                    var failure:String = hunter.step(spots[id], autoTeleport, status);
                    if (failure != null)
                    {
                        stop(failure);
                    }
                    return true;
                }
            }
            return false;
        }

        private function challenge(id:Number, npcId:Number):void
        {
            if (goTo(npcId) && allow("boss" + id, quest(id).name))
            {
                status("Khiêu chiến " + npcData(npcId).name);
                core.remote.clickNpc(npcId);
            }
        }

        private function askSpot(id:Number):void
        {
            waiting = core.remote.call("autoHuntSpot", new Responder(function (reply:Object):void
            {
                waiting = false;
                spots[id] = reply != null ? reply : {"flag":false};
            }, onFault), id);
        }

        private function quest(id:Number):Object
        {
            return core.data.getData(predef.TBL_QUEST, id);
        }

        private function isMain(template:Object):Boolean
        {
            return template.type == 1 || template.type == 2;
        }

        private function nextQuest():Object
        {
            var groups:Object = core.data.gameDataIndex[predef.TBL_QUEST];
            var best:Object;
            var bestRank:Number = Number.MAX_VALUE;
            for (var group:String in groups)
            {
                for each (var entry:Object in groups[group])
                {
                    var id:Number = entry is Number || entry is String ? Number(entry) : Number(entry.id);
                    var template:Object = quest(id);
                    if (template == null || done[id] || !isMain(template) || !core.player.canTakeQuest(id))
                    {
                        continue;
                    }
                    var npc:Object = npcData(template.startNpc);
                    if (npc == null)
                    {
                        continue;
                    }
                    var rank:Number = (npc.posMapId == core.player.posMapId ? 0 : 1000000) + id;
                    if (rank < bestRank)
                    {
                        best = template;
                        bestRank = rank;
                    }
                }
            }
            return best;
        }

        private function npcData(id:Object):Object
        {
            return core.data.getData(predef.TBL_NPC, Number(id));
        }

        private function finish(id:Number, template:Object):void
        {
            if (goTo(template.finishNpc) && allow("finish" + id, template.name))
            {
                done[id] = true;
                status("Trả nhiệm vụ: " + template.name);
                core.remote.call("finishQuest", new Responder(onFinished, onFault), {
                    "i":id,
                    "s":0,
                    "n":Number(template.finishNpc)
                });
            }
        }

        private function onFinished(reply:Object):void
        {
            try
            {
                core.view.getUI(viewManager.PANEL_QUEST).onFinishQuest(reply);
            }
            catch (error:Error)
            {
                trace("[auto] " + error.getStackTrace());
            }
        }

        private function take(template:Object):void
        {
            var id:Number = Number(template.id);
            if (goTo(template.startNpc) && allow("take" + id, template.name))
            {
                status("Nhận nhiệm vụ: " + template.name);
                core.remote.takeQuest(id, Number(template.startNpc));
            }
        }

        private function allow(action:String, name:String):Boolean
        {
            attempts[action] = int(attempts[action]) + 1;
            if (attempts[action] <= MAX_ATTEMPTS)
            {
                return true;
            }
            stop("Dừng: server không chấp nhận \"" + name + "\".");
            return false;
        }

        private function goTo(npcId:Object):Boolean
        {
            var npc:Object = npcData(npcId);
            if (npc == null)
            {
                stop("Dừng: không tìm thấy NPC " + npcId + ".");
                return false;
            }
            var player:Object = core.player;
            var sameMap:Boolean = npc.posMapId == player.posMapId;
            var dx:Number = player.posX - Number(npc.posX);
            var dy:Number = player.posY - Number(npc.posY);
            if (sameMap && Math.sqrt(dx * dx + dy * dy) <= TALK_DISTANCE)
            {
                destination = null;
                return true;
            }
            var position:String = player.posMapId + ":" + player.posX + "," + player.posY;
            var fresh:Boolean = destination != String(npcId);
            idleWalks = !fresh && position == lastPosition ? idleWalks + 1 : 0;
            if (idleWalks >= (sameMap ? MAX_IDLE_WALKS : MAX_TRAVEL_TICKS))
            {
                stop(sameMap ? "Dừng: không đi được tới " + npc.name + "." : "Dừng: " + npc.name + (autoTeleport ? " ở bản đồ khác, dịch chuyển không thành (thiếu Vàng hoặc bản đồ cấm)." : " ở bản đồ khác. Bật tự dùng Tiêu Diêu Phù, hoặc tự tới đó rồi bấm Bắt đầu."));
                return false;
            }
            var arrived:Boolean = lastPosition != null && lastPosition.split(":")[0] != String(player.posMapId);
            if (fresh || (sameMap && (arrived || idleWalks >= 2)))
            {
                if (sameMap)
                {
                    status("Đi tới " + npc.name);
                    player.closeTo(int(npc.posX), int(npc.posY));
                }
                else if (autoTeleport)
                {
                    status("Dịch chuyển tới " + npc.name);
                    core.remote.useTransport(Number(npc.posMapId), true);
                }
                else
                {
                    links.linkHandler(new TextEvent(TextEvent.LINK, false, false, "L_N|" + npcId + "|" + npc.name), stage);
                }
            }
            destination = String(npcId);
            lastPosition = position;
            return false;
        }
    }
}
