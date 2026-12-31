package
{
    public class Hunter
    {
        private static const STEP:int = 200;
        private static const MAX_TICKS_WITHOUT_BATTLE:int = 60;
        private static const MAX_TRAVEL_TICKS:int = 4;

        private var core:Object;
        private var anchorX:int;
        private var anchorY:int;
        private var mapId:int;
        private var direction:int;
        private var vertical:Boolean;
        private var lastPosition:String;
        private var stuck:int;
        private var quiet:int;
        private var travel:int;

        public function Hunter(gameCore:Object)
        {
            core = gameCore;
            reset();
        }

        public function reset():void
        {
            mapId = 0;
            direction = 1;
            vertical = false;
            lastPosition = null;
            stuck = 0;
            quiet = 0;
            travel = 0;
        }

        public function onBattle():void
        {
            quiet = 0;
        }

        public function step(spot:Object, autoTeleport:Boolean, status:Function):String
        {
            var player:Object = core.player;
            if (player.posMapId != spot.mapId)
            {
                mapId = 0;
                if (!autoTeleport)
                {
                    return "Dừng: cần đánh " + spot.monster + " ở " + spot.mapName + ". Bật tự dùng Tiêu Diêu Phù, hoặc tự tới đó rồi bấm Bắt đầu.";
                }
                if (travel == 0)
                {
                    status("Dịch chuyển tới " + spot.mapName);
                    core.remote.useTransport(Number(spot.mapId), true);
                }
                travel++;
                return travel > MAX_TRAVEL_TICKS ? "Dừng: không dịch chuyển được tới " + spot.mapName + "." : null;
            }
            travel = 0;
            if (mapId != spot.mapId)
            {
                mapId = spot.mapId;
                anchorX = player.posX;
                anchorY = player.posY;
                quiet = 0;
            }
            if (++quiet > MAX_TICKS_WITHOUT_BATTLE)
            {
                return "Dừng: đi mãi không gặp " + spot.monster + ".";
            }
            var position:String = player.posX + "," + player.posY;
            stuck = position == lastPosition ? stuck + 1 : 0;
            lastPosition = position;
            if (stuck >= 2)
            {
                vertical = !vertical;
                stuck = 0;
            }
            direction = -direction;
            status("Đánh " + spot.monster + " (cấp " + spot.level + ") ở " + spot.mapName);
            player.closeTo(anchorX + (vertical ? 0 : direction * STEP), anchorY + (vertical ? direction * STEP : 0));
            return null;
        }
    }
}
