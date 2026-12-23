// 由 scripts/sync.js 生成，请修改源 JSON。
module.exports = {
  "answer": {
    "trace_id": "demo-first",
    "data": {
      "session_id": "s001",
      "answer_id": "a001",
      "conclusion": "这篇李白资料仅用于接口联调，没有可供参考的出装建议。",
      "suggestions": [
        "点击引用查看测试条目。",
        "学习出装时请查阅适用于当前游戏版本的正式攻略。"
      ],
      "risks": [
        "将测试数据当作真实攻略可能导致误判。"
      ],
      "citations": [
        {
          "knowledge_id": "k001",
          "title": "测试用：李白英雄玩法",
          "game_version": "TEST_VERSION",
          "revision": 1
        }
      ]
    }
  },
  "follow-up": {
    "trace_id": "demo-follow-up",
    "data": {
      "session_id": "s001",
      "answer_id": "a002",
      "conclusion": "目前没有可核实的李白连招资料。你想了解清野还是团战时的连招？",
      "suggestions": [],
      "risks": [],
      "citations": []
    }
  },
  "error": {
    "trace_id": "demo-error",
    "error": {
      "code": "upstream_timeout",
      "message": "请求失败，请重试"
    }
  }
}
